package main

import (
	"flag"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

func parseFileSize(sizeStr string) (int64, error) {
	sizeStr = strings.TrimSpace(sizeStr)
	if strings.HasSuffix(sizeStr, "G") {
		size, err := strconv.ParseInt(strings.TrimSuffix(sizeStr, "G"), 10, 64)
		if err != nil {
			return 0, err
		}
		return size * 1024 * 1024 * 1024, nil
	} else if strings.HasSuffix(sizeStr, "M") {
		size, err := strconv.ParseInt(strings.TrimSuffix(sizeStr, "M"), 10, 64)
		if err != nil {
			return 0, err
		}
		return size * 1024 * 1024, nil
	} else if strings.HasSuffix(sizeStr, "K") {
		size, err := strconv.ParseInt(strings.TrimSuffix(sizeStr, "K"), 10, 64)
		if err != nil {
			return 0, err
		}
		return size * 1024, nil
	} else {
		// Default to bytes
		size, err := strconv.ParseInt(sizeStr, 10, 64)
		if err != nil {
			return 0, err
		}
		return size, nil
	}
}

func main() {
	// Command-line flags
	filePath := flag.String("file", "testfile", "Path to the test file")
	blockSize := flag.Int("bs", 4096, "Block size in bytes")
	testDuration := flag.Int("time", 10, "Test duration in seconds")
	parallelism := flag.Int("threads", 1, "Number of parallel threads")
	mode := flag.String("mode", "write", "Mode: read, write, or mixed")
	writeRatio := flag.Int("write-ratio", 50, "Write-to-read ratio (0-100)")
	randomIO := flag.Bool("random", false, "Enable random I/O. Set to false for sequential I/O.")
	fileSizeStr := flag.String("filesize", "1G", "Size of the file (e.g., 1G, 500M, 1024K, or just a number for MB)")
	flag.Parse()

	// Parse file size
	fileSize, err := parseFileSize(*fileSizeStr)
	if err != nil {
		fmt.Printf("Invalid file size: %v\n", err)
		return
	}

	// Display provided parameters
	fmt.Printf("Starting test with the following parameters:\n")
	fmt.Printf("File Path: %s\n", *filePath)
	fmt.Printf("Block Size: %d bytes\n", *blockSize)
	fmt.Printf("Test Duration: %d seconds\n", *testDuration)
	fmt.Printf("Number of Threads: %d\n", *parallelism)
	fmt.Printf("Mode: %s\n", *mode)
	fmt.Printf("Write-to-Read Ratio: %d%%\n", *writeRatio)
	fmt.Printf("Random I/O: %v\n", *randomIO)
	fmt.Printf("File Size: %d bytes\n", fileSize)

	// Open file for testing
	file, err := os.Create(*filePath)
	if err != nil {
		fmt.Printf("Error creating file: %v\n", err)
		return
	}
	defer os.Remove(*filePath)
	defer file.Close()

	// Ensure the file is large enough for random access
	if err := file.Truncate(fileSize); err != nil {
		fmt.Printf("Error setting file size: %v\n", err)
		return
	}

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
							if *randomIO {
								offset := rand.Int63n(fileSize - int64(*blockSize)) // Random offset within file size
								file.Seek(offset, io.SeekStart)
							}
							if _, err := file.Write(block); err != nil {
								fmt.Printf("Error writing to file: %v\n", err)
								return
							}
							count++
						}
					}

					if *mode == "read" || *mode == "mixed" {
						if rand.Intn(100) >= *writeRatio {
							if *randomIO {
								offset := rand.Int63n(fileSize - int64(*blockSize)) // Random offset within file size
								file.Seek(offset, io.SeekStart)
							} else {
								file.Seek(0, io.SeekStart) // Sequential I/O starts from the beginning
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
