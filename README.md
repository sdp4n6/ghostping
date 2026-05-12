# GhostPing

A lightweight, concurrent TCP host scanner written in Go.

GhostPing validates target hosts, scans configurable TCP ports through a bounded worker pool, and reports results in either human-readable or JSON format. Designed for fast reachability sweeps across subnets or curated target lists.

## Features

- Concurrent scanning via a fixed worker pool (no goroutine explosion on large input sets)
- Configurable TCP port list, per-target timeout, and worker count
- Accepts targets via CLI flag (`-t`) or newline-delimited file (`-f`)
- Validates IPs and resolves hostnames before dialing
- Output modes: human-readable summary or machine-parseable JSON
- Verbose mode logs worker-to-host assignment for debugging

## Installation

Requires Go 1.26 or later.

```bash
git clone https://github.com/<your-github-username>/GhostPing.git
cd GhostPing
go build -o GhostPing main.go
```

Or build for all supported targets:

```bash
./build.sh
```

## Usage

```bash
# Scan a single host
./GhostPing -t 8.8.8.8

# Scan multiple hosts from CLI
./GhostPing -t 192.168.1.1,192.168.1.10,example.com

# Scan from file
./GhostPing -f targets.txt

# Custom ports, workers, and timeout
./GhostPing -f targets.txt -ports 22,80,443,8080 -workers 50 -timeout 1s

# JSON output for piping
./GhostPing -f targets.txt -json > results.json

# Verbose worker activity
./GhostPing -f targets.txt -v

## Flags

| Flag       | Default | Description                                              |
|------------|---------|----------------------------------------------------------|
| `-t`       | —       | Comma-separated target list                              |
| `-f`       | —       | Path to file containing newline-separated targets        |
| `-ports`   | `80,443`| Comma-separated TCP ports to probe                       |
| `-workers` | `20`    | Concurrent worker count (capped at host count)           |
| `-timeout` | `2s`    | Per-connection timeout (e.g. `500ms`, `2s`, `1m`)        |
| `-v`       | `false` | Verbose worker logging                                   |
| `-json`    | `false` | Emit results as JSON                                     |

## Output Example

Human-readable:
```
[UP   ↑]    8.8.8.8                 12.4ms
[DOWN ↓]    192.168.1.99            timeout
Scanned: 2 | Up: 1 | Down: 1
```

JSON:

```json
{
  "results": [
    { "hostname": "8.8.8.8", "status": true, "latency_ms": 12400000 }
  ],
  "summary": { "scanned": 1, "up": 1, "down": 0 }
}
```

Note: `latency_ms` is emitted in nanoseconds (Go's native `time.Duration` JSON encoding). Divide by 1,000,000 for milliseconds.

## Project Layout
GhostPing/
├── main.go         # current implementation
├── go.mod
├── build.sh        # cross-compile for linux/macos/windows × amd64/arm64

## Disclaimer

For authorized network reconnaissance and defensive testing only. Use against systems you own or have explicit permission to scan.

## License

MIT License

Copyright (c) 2026

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

