package main

import (
	"bufio"
	"crypto/aes"
	"crypto/cipher"
	"crypto/md5"
	"crypto/rand"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"runtime"
	"sync"
	"time"
)

const (
	// Buffer size for reading chunks (64KB)
	BufferSize = 64 * 1024
	// Channel buffer size for worker communication
	ChannelBuffer = 100
)

// Job represents a work item for encryption/decryption
type Job struct {
	ID   int
	Data []byte
}

// Result represents the output of a job
type Result struct {
	ID   int
	Data []byte
	Err  error
}

// Stats tracks performance metrics
type Stats struct {
	StartTime    time.Time
	LinesRead    int64
	LinesWritten int64
	BytesRead    int64
	BytesWritten int64
	Workers      int
}

func (s *Stats) Log() {
	duration := time.Since(s.StartTime)
	log.Printf("Processing completed in %v", duration)
	log.Printf("Lines processed: %d", s.LinesRead)
	log.Printf("Bytes read: %d (%.2f MB)", s.BytesRead, float64(s.BytesRead)/1024/1024)
	log.Printf("Bytes written: %d (%.2f MB)", s.BytesWritten, float64(s.BytesWritten)/1024/1024)
	log.Printf("Workers used: %d", s.Workers)
	if duration > 0 {
		log.Printf("Processing speed: %.2f MB/s", float64(s.BytesRead)/duration.Seconds()/1024/1024)
	}
}

// createHash creates a 32-byte hash from the key for AES-256
// Uses a more secure approach by combining multiple hash rounds
func createHash(key string) []byte {
	hasher := md5.New()
	hasher.Write([]byte(key))
	hash1 := hasher.Sum(nil)

	hasher.Reset()
	hasher.Write(append(hash1, []byte(key)...)) // Add original key for more entropy
	hash2 := hasher.Sum(nil)

	return append(hash1, hash2...)
}

// encrypt encrypts data using AES-GCM
func encrypt(data []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nonce, nonce, data, nil)
	return ciphertext, nil
}

// decrypt decrypts data using AES-GCM
func decrypt(data []byte, key []byte) ([]byte, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return nil, fmt.Errorf("ciphertext too short")
	}

	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt: %w", err)
	}

	return plaintext, nil
}

// encryptWorker processes encryption jobs
func encryptWorker(id int, jobs <-chan Job, results chan<- Result, key []byte, wg *sync.WaitGroup) {
	defer wg.Done()
	log.Printf("Encryption worker %d started", id)

	processed := 0
	for job := range jobs {
		encrypted, err := encrypt(job.Data, key)
		results <- Result{
			ID:   job.ID,
			Data: encrypted,
			Err:  err,
		}
		processed++
	}

	log.Printf("Encryption worker %d finished, processed %d jobs", id, processed)
}

// decryptWorker processes decryption jobs
func decryptWorker(id int, jobs <-chan Job, results chan<- Result, key []byte, wg *sync.WaitGroup) {
	defer wg.Done()
	log.Printf("Decryption worker %d started", id)

	processed := 0
	for job := range jobs {
		decrypted, err := decrypt(job.Data, key)
		results <- Result{
			ID:   job.ID,
			Data: decrypted,
			Err:  err,
		}
		processed++
	}

	log.Printf("Decryption worker %d finished, processed %d jobs", id, processed)
}

// processFile handles the main file processing logic
func processFile(inputFile, outputFile, keyStr string, isEncrypt bool) error {
	stats := &Stats{
		StartTime: time.Now(),
		Workers:   runtime.NumCPU(),
	}

	log.Printf("Starting %s operation", map[bool]string{true: "encryption", false: "decryption"}[isEncrypt])
	log.Printf("Input file: %s", inputFile)
	log.Printf("Output file: %s", outputFile)
	log.Printf("Using %d worker goroutines", stats.Workers)
	log.Printf("Processing JSON records with sensitive data - ensuring secure encryption")

	// Create encryption key
	key := createHash(keyStr)
	log.Printf("Encryption key hash: %s", hex.EncodeToString(key)[:16]+"...")

	// Open input file
	inFile, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inFile.Close()

	// Create output file
	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Create channels for job distribution
	jobs := make(chan Job, ChannelBuffer)
	results := make(chan Result, ChannelBuffer)

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < stats.Workers; i++ {
		wg.Add(1)
		if isEncrypt {
			go encryptWorker(i, jobs, results, key, &wg)
		} else {
			go decryptWorker(i, jobs, results, key, &wg)
		}
	}

	// Result collector
	resultMap := make(map[int]Result)
	var resultWg sync.WaitGroup
	resultWg.Add(1)

	go func() {
		defer resultWg.Done()
		for result := range results {
			if result.Err != nil {
				log.Printf("Error processing job %d: %v", result.ID, result.Err)
				continue
			}
			resultMap[result.ID] = result
		}
	}()

	// Read and process file
	scanner := bufio.NewScanner(inFile)
	scanner.Buffer(make([]byte, BufferSize), BufferSize*2)

	jobID := 0
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}

		// Create a copy of the line data
		lineData := make([]byte, len(line))
		copy(lineData, line)

		jobs <- Job{
			ID:   jobID,
			Data: lineData,
		}

		stats.LinesRead++
		stats.BytesRead += int64(len(line))
		jobID++

		if stats.LinesRead%10000 == 0 {
			log.Printf("Read %d lines so far...", stats.LinesRead)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	// Close jobs channel and wait for workers
	close(jobs)
	wg.Wait()
	close(results)
	resultWg.Wait()

	log.Printf("All workers finished, writing results...")

	// Write results in order
	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	for i := 0; i < jobID; i++ {
		result, exists := resultMap[i]
		if !exists {
			log.Printf("Warning: missing result for job %d", i)
			continue
		}

		if isEncrypt {
			// For encryption, encode as hex
			encoded := hex.EncodeToString(result.Data)
			_, err := writer.WriteString(encoded + "\n")
			if err != nil {
				return fmt.Errorf("failed to write encrypted data: %w", err)
			}
			stats.BytesWritten += int64(len(encoded) + 1)
		} else {
			// For decryption, write raw data
			_, err := writer.Write(result.Data)
			if err != nil {
				return fmt.Errorf("failed to write decrypted data: %w", err)
			}
			_, err = writer.WriteString("\n")
			if err != nil {
				return fmt.Errorf("failed to write newline: %w", err)
			}
			stats.BytesWritten += int64(len(result.Data) + 1)
		}

		stats.LinesWritten++

		if stats.LinesWritten%10000 == 0 {
			log.Printf("Wrote %d lines so far...", stats.LinesWritten)
		}
	}

	stats.Log()
	return nil
}

// processEncryptedFile handles decryption of hex-encoded file
func processEncryptedFile(inputFile, outputFile, keyStr string) error {
	stats := &Stats{
		StartTime: time.Now(),
		Workers:   runtime.NumCPU(),
	}

	log.Printf("Starting decryption operation")
	log.Printf("Input file: %s", inputFile)
	log.Printf("Output file: %s", outputFile)
	log.Printf("Using %d worker goroutines", stats.Workers)

	// Create encryption key
	key := createHash(keyStr)
	log.Printf("Decryption key hash: %s", hex.EncodeToString(key)[:16]+"...")

	// Open input file
	inFile, err := os.Open(inputFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer inFile.Close()

	// Create output file
	outFile, err := os.Create(outputFile)
	if err != nil {
		return fmt.Errorf("failed to create output file: %w", err)
	}
	defer outFile.Close()

	// Create channels for job distribution
	jobs := make(chan Job, ChannelBuffer)
	results := make(chan Result, ChannelBuffer)

	// Start worker pool
	var wg sync.WaitGroup
	for i := 0; i < stats.Workers; i++ {
		wg.Add(1)
		go decryptWorker(i, jobs, results, key, &wg)
	}

	// Result collector
	resultMap := make(map[int]Result)
	var resultWg sync.WaitGroup
	resultWg.Add(1)

	go func() {
		defer resultWg.Done()
		for result := range results {
			if result.Err != nil {
				log.Printf("Error processing job %d: %v", result.ID, result.Err)
				continue
			}
			resultMap[result.ID] = result
		}
	}()

	// Read and process file
	scanner := bufio.NewScanner(inFile)
	scanner.Buffer(make([]byte, BufferSize), BufferSize*2)

	jobID := 0
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 {
			continue
		}

		// Decode hex string
		decoded, err := hex.DecodeString(line)
		if err != nil {
			log.Printf("Failed to decode hex line %d: %v", jobID, err)
			continue
		}

		jobs <- Job{
			ID:   jobID,
			Data: decoded,
		}

		stats.LinesRead++
		stats.BytesRead += int64(len(line))
		jobID++

		if stats.LinesRead%10000 == 0 {
			log.Printf("Read %d lines so far...", stats.LinesRead)
		}
	}

	if err := scanner.Err(); err != nil {
		return fmt.Errorf("error reading file: %w", err)
	}

	// Close jobs channel and wait for workers
	close(jobs)
	wg.Wait()
	close(results)
	resultWg.Wait()

	log.Printf("All workers finished, writing results...")

	// Write results in order
	writer := bufio.NewWriter(outFile)
	defer writer.Flush()

	for i := 0; i < jobID; i++ {
		result, exists := resultMap[i]
		if !exists {
			log.Printf("Warning: missing result for job %d", i)
			continue
		}

		_, err := writer.Write(result.Data)
		if err != nil {
			return fmt.Errorf("failed to write decrypted data: %w", err)
		}
		_, err = writer.WriteString("\n")
		if err != nil {
			return fmt.Errorf("failed to write newline: %w", err)
		}

		stats.BytesWritten += int64(len(result.Data) + 1)
		stats.LinesWritten++

		if stats.LinesWritten%10000 == 0 {
			log.Printf("Wrote %d lines so far...", stats.LinesWritten)
		}
	}

	stats.Log()
	return nil
}

func main() {
	// Set up logging
	log.SetFlags(log.LstdFlags | log.Lshortfile)

	if len(os.Args) < 2 {
		fmt.Println("Usage: go run main.go <encrypt|decrypt> [options]")
		fmt.Println()
		fmt.Println("Encrypt:")
		fmt.Println("  go run main.go encrypt --file ./imp-data.txt --key bHB&fuw2GD*I@B --out ./imp-data-enc.txt")
		fmt.Println()
		fmt.Println("Decrypt:")
		fmt.Println("  go run main.go decrypt --file ./imp-data-enc.txt --key bHB&fuw2GD*I@B --out ./imp-data.txt")
		os.Exit(1)
	}

	command := os.Args[1]

	var fileFlag, keyFlag, outFlag *string
	var fs *flag.FlagSet

	switch command {
	case "encrypt":
		fs = flag.NewFlagSet("encrypt", flag.ExitOnError)
		fileFlag = fs.String("file", "", "Path to the input file")
		keyFlag = fs.String("key", "", "Encryption key")
		outFlag = fs.String("out", "", "Path to the output encrypted file")
	case "decrypt":
		fs = flag.NewFlagSet("decrypt", flag.ExitOnError)
		fileFlag = fs.String("file", "", "Path to the encrypted file")
		keyFlag = fs.String("key", "", "Encryption key")
		outFlag = fs.String("out", "", "Path to the output decrypted file")
	default:
		log.Fatalf("Unknown command: %s. Use 'encrypt' or 'decrypt'", command)
	}

	if err := fs.Parse(os.Args[2:]); err != nil {
		log.Fatalf("Error parsing flags: %v", err)
	}

	// Validate required flags
	if *fileFlag == "" || *keyFlag == "" || *outFlag == "" {
		log.Fatal("All flags (--file, --key, --out) are required")
	}

	// Check if input file exists
	if _, err := os.Stat(*fileFlag); os.IsNotExist(err) {
		log.Fatalf("Input file does not exist: %s", *fileFlag)
	}

	log.Printf("Starting %s operation with %d CPU cores", command, runtime.NumCPU())

	var err error
	switch command {
	case "encrypt":
		err = processFile(*fileFlag, *outFlag, *keyFlag, true)
	case "decrypt":
		err = processEncryptedFile(*fileFlag, *outFlag, *keyFlag)
	}

	if err != nil {
		log.Fatalf("Operation failed: %v", err)
	}

	log.Printf("%s operation completed successfully!", command)
}
