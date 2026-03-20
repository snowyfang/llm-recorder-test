package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/snowyfang/llm-recorder-go"
)

func main() {
	fmt.Println("Starting LLM Recorder Test...")

	// 1. Initialize storage (saving to test_traffic.jsonl)
	storage := llmrecorder.NewJSONLStorage("test_traffic.jsonl")

	// 2. Wrap default transport with RecordingTransport
	client := &http.Client{
		Transport: llmrecorder.NewRecordingTransport(http.DefaultTransport, storage),
	}

	// 3. Simulate an LLM Request (using a public HTTP bin for testing)
	url := "https://httpbin.org/post"
	requestBody := []byte(`{"model": "gpt-4", "messages": [{"role": "user", "content": "Hello, recorder!"}]}`)
	
	fmt.Printf("Sending simulated LLM request to %s...\n", url)
	resp, err := client.Post(url, "application/json", bytes.NewBuffer(requestBody))
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		return
	}
	defer resp.Body.Close()

	// Read response to trigger the full recording
	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("Response Status: %d\n", resp.StatusCode)
	fmt.Printf("Response Body Length: %d\n", len(body))

	// Give it a moment to write to the file
	time.Sleep(1 * time.Second)

	// 4. Verify the recording
	fmt.Println("\nVerifying recorded data in test_traffic.jsonl...")
	recordedData, err := os.ReadFile("test_traffic.jsonl")
	if err != nil {
		fmt.Printf("Error reading recorded file: %v\n", err)
		return
	}

	if len(recordedData) > 0 {
		fmt.Println("✅ Success! Traffic has been recorded.")
		fmt.Println("Recorded Content Snippet:")
		fmt.Println(string(recordedData))
	} else {
		fmt.Println("❌ Failure: Recording file is empty.")
	}
}
