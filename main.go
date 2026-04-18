package main

import (
	"bufio"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const (
	bufferSize  = 16 * 1024 * 1024 // 16MB buffer
	channelSize = 100_000
)

type Job struct {
	line []byte
}

type Result struct {
	output []byte
}

var totalLines uint64

func worker(jobs <-chan Job, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()

	for job := range jobs {
		hash := md5.Sum(job.line)
		hashStr := hex.EncodeToString(hash[:])

		out := make([]byte, 0, len(job.line)+3+32+1)
		out = append(out, job.line...)
		out = append(out, ' ', ':', ':', ' ')
		out = append(out, hashStr...)
		out = append(out, '\n')

		results <- Result{output: out}

		atomic.AddUint64(&totalLines, 1)
	}
}

func main() {
	if len(os.Args) < 3 {
		fmt.Println("Uso: programa input.txt output.txt")
		return
	}

	start := time.Now()

	inputFile := os.Args[1]
	outputFile := os.Args[2]

	in, err := os.Open(inputFile)
	if err != nil {
		panic(err)
	}
	defer in.Close()

	out, err := os.Create(outputFile)
	if err != nil {
		panic(err)
	}
	defer out.Close()

	reader := bufio.NewReaderSize(in, bufferSize)
	writer := bufio.NewWriterSize(out, bufferSize)

	jobs := make(chan Job, channelSize)
	results := make(chan Result, channelSize)

	numWorkers := runtime.NumCPU() * 2

	var wg sync.WaitGroup

	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go worker(jobs, results, &wg)
	}

	var writerWg sync.WaitGroup
	writerWg.Add(1)
	go func() {
		defer writerWg.Done()
		for res := range results {
			writer.Write(res.output)
		}
	}()

	// leitura
	for {
		line, err := reader.ReadBytes('\n')
		if len(line) > 0 {
			if line[len(line)-1] == '\n' {
				line = line[:len(line)-1]
			}

			copyLine := make([]byte, len(line))
			copy(copyLine, line)

			jobs <- Job{line: copyLine}
		}

		if err != nil {
			break
		}
	}

	close(jobs)
	wg.Wait()
	close(results)
	writerWg.Wait()
	writer.Flush()

	elapsed := time.Since(start)
	lines := atomic.LoadUint64(&totalLines)

	fmt.Println("===================================")
	fmt.Printf("Total de linhas: %d\n", lines)
	fmt.Printf("Tempo total: %s\n", elapsed)
	fmt.Printf("Tempo (ms): %d ms\n", elapsed.Milliseconds())

	fmt.Println("===================================")
}
