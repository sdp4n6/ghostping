package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Results struct represents the outcome of scanning a single host
type Results struct {
	Hostname string        `json:"hostname"`
	Status   bool          `json:"status"`
	Latency  time.Duration `json:"latency_ms"`
}

// Summary holds final scan stats
type Summary struct {
	Scanned int `json:"scanned"`
	Up      int `json:"up"`
	Down    int `json:"down"`
}

// ScanOutput wrapper struct for full JSON output
type ScanOutput struct {
	Results []Results `json:"results"`
	Summary Summary   `json:"summary"`
}

// validateHosts accepts a slice of hosts and validates each entry as either
// a parseable IP or resolvable hostname. Returns fale on first failure
func validateHosts(address []string) bool {
	for _, addr := range address {
		if net.ParseIP(addr) != nil {
			continue // Valid IP
		}
		// Attempt DNS resolution to validate hostname
		if _, err := net.LookupHost(addr); err != nil {
			return false
		}
	}
	return true
}

// validatePorts accepts a slice of ports and validates each entry as a port between 1-65535
func validatePorts(ports []string) bool {
	for _, port := range ports {
		portInt, err := strconv.Atoi(port)
		if err != nil {
			return false
		}
		if portInt < 1 || portInt > 65535 {
			return false
		}
	}
	return true
}

// cleanInput trims leading and trailing whitespace from each host entry.
// Used to sanitize a comma-seperated CLI input
func cleanInput(input []string) []string {
	for i, v := range input {
		input[i] = strings.TrimSpace(v)
	}
	return input
}

// tcpDial attempts a TCP connection on ports 80 then 443 with a 2 second timeout.
// Returns a Results struct indicating reachability and connection latency.
func tcpDial(host string, ports []string, timeout time.Duration) Results {
	// Declare the testing ports

	// Get the current time to calculate latency
	tNow := time.Now()

	// Iterate over each port in `ports` to test connections
	for _, port := range ports {
		// Perform TCP dial on IP:PORT with a 2 second timeout
		conn, err := net.DialTimeout("tcp", host+":"+port, timeout)
		if err != nil {
			// If connection fails, try next port
			continue
		}
		// Close TCP connection when job is done
		defer conn.Close()
		// Return Results structure with host that is reachable
		return Results{
			Hostname: host,
			Status:   true,
			Latency:  time.Since(tNow),
		}
	}
	// Return Results structure with host that is unreachable
	return Results{
		Hostname: host,
		Status:   false,
	}
}

// worker reads host strings from the jobs channel, scans each one via tcpDial,
// and sends the restult into results channel. Exits when jobs is closed.
func worker(id int, jobs chan string, ch chan Results, verbose bool, ports []string, timeout time.Duration) {
	for job := range jobs {
		if verbose {
			fmt.Printf("[* worker %d] scanning %s\n", id, job)
		}
		ch <- tcpDial(job, ports, timeout)
	}
}

// runScan launches fixed pool of workers, feeds hosts into jobs channel,
// and waits for all workers to complete before closing results channel.
func runScan(hosts []string, ch chan Results, jobs chan string, workerCount int, verbose bool, ports []string, timeout time.Duration) {
	// Create Wait Group for goroutines
	var wg sync.WaitGroup

	// Cap workers to host count - no point spawning idle goroutines
	if workerCount > len(hosts) {
		workerCount = len(hosts)
	}

	wg.Add(workerCount)

	// Launch fixed worker pool - workers block on jobs channel until work arrives
	for i := 0; i < workerCount; i++ {
		go func(id int) {
			defer wg.Done()
			worker(id, jobs, ch, verbose, ports, timeout)
		}(i)
	}

	// Feed hosts into jobs queue
	for _, host := range hosts {
		jobs <- host
	}

	// Clsoing jobs signals works to exit their range loops
	close(jobs)

	// Block until all workers have finished
	wg.Wait()

	// Signal printResults that no more results are incoming
	close(ch)
}

// printResults ranges over result channel, prints each outcome,
// and displays a final summary once channel is closed
func printResults(ch chan Results, jsonOutput bool) {
	// Initiate counters for UP, DOWN, and Scanned Hosts
	upCount := 0
	downCount := 0

	// Hold Results
	var allResults []Results

	// Iterate each result in the channel
	for result := range ch {
		// Reachable hosts print this message, and increment the upCount counter
		if result.Status {
			upCount++
		} else {
			downCount++
		}
		allResults = append(allResults, result)
	}

	if jsonOutput {
		// Build wrapper struct and marshal to formatted JSON
		output := ScanOutput{
			Results: allResults,
			Summary: Summary{
				Scanned: upCount + downCount,
				Up:      upCount,
				Down:    downCount,
			},
		}

		// JSON Marshal and Print
		data, err := json.MarshalIndent(output, "", "	")
		if err != nil {
			fmt.Println("[!] Error Marshalling JSON:", err)
			return
		}
		fmt.Println(string(data))
	} else {
		// Human Readable terminal output
		for _, result := range allResults {
			if result.Status {
				fmt.Printf("[UP   ↑]\t%-20s\t%v\n", result.Hostname, result.Latency)
			} else {
				fmt.Printf("[DOWN ↓]\t%-20s\ttimeout\n", result.Hostname)
			}
		}
		fmt.Printf("\n---\nScanned: %v | Up: %v | Down: %v\n", upCount+downCount, upCount, downCount)
	}
}

// readFromFile opens a file and returns a slice of non-empty trimmed lines.
// Uses bufio.Scanner for cross-platform line ending support
func readFromFile(filePath string) ([]string, error) {
	f, err := os.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var hosts []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" {
			hosts = append(hosts, line)
		}
	}
	return hosts, scanner.Err()
}

func main() {

	// -- ARGUMENT PARSER -- //
	commandTargets := flag.String("t", "", "Comma seperated list of targets")
	fileTargets := flag.String("f", "", "File containg Target IPs")
	workerCount := flag.Int("workers", 20, "Number of concurrent workers")
	ports := flag.String("ports", "80,443", "Ports to scan e.g. -ports 22,80,443")
	verbose := flag.Bool("v", false, "Print which worker is handling each host")
	timeout := flag.Duration("timeout", 2*time.Second, "Scan Timeout e.g. 500ms, 2s, 1m")
	jsonOutput := flag.Bool("json", false, "Output results as JSON e.g. > output.json")
	flag.Parse()

	// Initialize an empty hosts slice, and add any hosts from the CLI or from a file
	var hosts []string

	// Parse the provide comma-seperated ports list from the command line and pass thru port validation
	portList := cleanInput(strings.Split(*ports, ","))
	if !validatePorts(portList) {
		fmt.Println("[!] Invalid port provided, ports must be between 1-65535")
		flag.Usage()
		os.Exit(1)
	}

	// Guard: exit if neither flag was provided
	if *commandTargets == "" && *fileTargets == "" {
		fmt.Println("[!] Error: provide -t or -f")
		flag.Usage()
		os.Exit(1)
	}

	// Guard: exit if both flags were provided simultaneously
	if *commandTargets != "" && *fileTargets != "" {
		fmt.Println("[!] Error: use -f or -t, not both")
		flag.Usage()
		os.Exit(1)
	}

	// Route to the appropriate input handler based on which flag was provided
	if *commandTargets != "" {
		// Split up the slice of CLI target IPs, and clean any extra space
		hosts = cleanInput(strings.Split(*commandTargets, ","))
		if !validateHosts(hosts) {
			fmt.Println("[!] One or more hosts could not be validated")
			flag.Usage()
			os.Exit(1)
		}
	} else if *fileTargets != "" {
		var err error
		hosts, err = readFromFile(*fileTargets)
		if err != nil {
			fmt.Println("[!] Error reading file:", err)
			os.Exit(1)
		}

		if !validateHosts(hosts) {
			fmt.Println("[!] One or more hosts could not be validated")
			flag.Usage()
			os.Exit(1)
		}
	}

	// Buffered Channel to pipe through the Results struct
	ch := make(chan Results, len(hosts))
	// Buffered Channel to pipe hosts through
	jobs := make(chan string, len(hosts))

	// runScan will initiate a scan of hosts
	runScan(hosts, ch, jobs, *workerCount, *verbose, portList, *timeout)
	// printResults will take the channel and print results to command line
	printResults(ch, *jsonOutput)
}
