package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"sync"
	"time"

	"golang.org/x/exp/rand"
)

func main() {
	// Command-line flags
	filePath := flag.String("file", "testfile", "Path to the test file")
	blockSize := flag.Int("bs", 4096, "Block size in bytes")
	testDuration := flag.Int("time", 10, "Test duration in seconds")
	parallelism := flag.Int("threads", 1, "Number of parallel threads")
	mode := flag.String("mode", "write", "Mode: read, write, or mixed")
	writeRatio := flag.Int("write-ratio", 50, "Write-to-read ratio (0-100)")
	flag.Parse()

	// Open file for testing
	file, err := os.Create(*filePath)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer os.Remove(*filePath)
	defer file.Close()

	// Prepare the data block
	block := make([]byte, *blockSize)
	for i := range block {
		block[i] = byte(i % 256)
	}

	var wg sync.WaitGroup
	stop := make(chan struct{})
	results := make(chan int64, *parallelism)

	// Start worker goroutines
	for i := 0; i < *parallelism; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			count := int64(0)
			for {
				select {
				case <-stop:
					results <- count
					return
				default:
					if *mode == "write" || *mode == "mixed" {
						if rand.Intn(100) < *writeRatio {
							if _, err := file.Write(block); err != nil {
								fmt.Printf("Error writing to file: %v\n", err)
								return
							}
							count++
						}
					}

					if *mode == "read" || *mode == "mixed" {
						if rand.Intn(100) >= *writeRatio {
							if _, err := file.Seek(0, io.SeekStart); err != nil {
								fmt.Printf("Error seeking file: %v\n", err)
								return
							}
							if _, err := file.Read(block); err != nil && err != io.EOF {
								fmt.Printf("Error reading file: %v\n", err)
								return
							}
							count++
						}
					}
				}
			}
		}(i)
	}

	// Run the test for the specified duration
	time.Sleep(time.Duration(*testDuration) * time.Second)
	close(stop)
	wg.Wait()

	// Aggregate results
	totalOps := int64(0)
	for i := 0; i < *parallelism; i++ {
		totalOps += <-results
	}

	// Calculate and display performance metrics
	totalData := totalOps * int64(*blockSize)
	throughput := float64(totalData) / float64(*testDuration) / (1024 * 1024) // MB/s
	fmt.Printf("Test completed:\n")
	fmt.Printf("Total Operations: %d\n", totalOps)
	fmt.Printf("Total Data: %d bytes\n", totalData)
	fmt.Printf("Throughput: %.2f MB/s\n", throughput)
}
