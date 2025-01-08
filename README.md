# iops-perf

A Go-based tool to measure disk performance, inspired by Diskspd.

## Features
- Support for read, write, and mixed I/O modes.
- Configurable block size, threads, and test duration.
- Performance metrics: IOPS, throughput, and latency.

## Usage
1. Clone the repository:
   ```bash
   git clone https://github.com/nrukavkov/iops-perf.git
   cd iops-perf
   ```

2. Build the project:
    ```bash
    go build -o iops-perf
    ```
3. Run the tool:
    ```bash
    ./iops-perf --help
    ```
4.  Use this command for local testing:
    ```bash
    go run . --file testfile --bs 4096 --time 10 --threads 4 --mode write
    ```
