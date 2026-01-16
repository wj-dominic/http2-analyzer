package main

import (
	"fmt"
	"log"
	"time"

	"github.com/wj-dominic/http2-analyzer/internal/export"
	"github.com/wj-dominic/http2-analyzer/internal/model"
)

func main() {
	// Create a sample capture
	capture := model.NewCapture()
	capture.Metadata = model.CaptureMetadata{
		SourceFile:   "sample.pcap",
		Filter:       "tcp.port == 443",
		CaptureTime:  time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		AnalyzedTime: time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC),
		TotalPackets: 250,
		TotalStreams: 2,
		TotalFrames:  15,
	}

	// Add Stream 1
	stream1 := model.NewStream(1)
	stream1.Method = "GET"
	stream1.Path = "/api/users"
	stream1.Status = "200"
	stream1.TotalBytes = 2048
	stream1.IsComplete = true

	// Add header frame
	frame1 := &model.Frame{
		GlobalIndex: 0,
		StreamIndex: 0,
		Type:        "HEADERS",
		StreamID:    1,
		Flags:       map[string]bool{"END_HEADERS": true},
		Length:      100,
		Timestamp:   time.Date(2024, 1, 15, 10, 30, 1, 0, time.UTC),
		SrcIP:       "192.168.1.100",
		DstIP:       "93.184.216.34",
		SrcPort:     54321,
		DstPort:     443,
		Headers: map[string]string{
			":method":    "GET",
			":path":      "/api/users",
			":scheme":    "https",
			":authority": "example.com",
			"user-agent": "http2-analyzer/1.0",
		},
	}
	stream1.AddFrame(frame1)

	// Add data frame
	frame2 := &model.Frame{
		GlobalIndex: 1,
		StreamIndex: 1,
		Type:        "DATA",
		StreamID:    1,
		Flags:       map[string]bool{"END_STREAM": true},
		Length:      1948,
		Timestamp:   time.Date(2024, 1, 15, 10, 30, 2, 0, time.UTC),
		SrcIP:       "93.184.216.34",
		DstIP:       "192.168.1.100",
		SrcPort:     443,
		DstPort:     54321,
		RawPayload:  []byte(`{"users":[{"id":1,"name":"Alice"},{"id":2,"name":"Bob"}]}`),
	}
	stream1.AddFrame(frame2)

	capture.Streams[1] = stream1

	// Add Stream 3
	stream3 := model.NewStream(3)
	stream3.Method = "POST"
	stream3.Path = "/api/data"
	stream3.Status = "201"
	stream3.TotalBytes = 512
	stream3.IsComplete = true
	capture.Streams[3] = stream3

	// Save to JSON
	outputPath := "/tmp/sample_export.json"
	if err := export.SaveJSON(capture, outputPath); err != nil {
		log.Fatalf("Failed to save JSON: %v", err)
	}

	fmt.Printf("✓ JSON saved to: %s\n", outputPath)

	// Load back to verify
	loaded, err := export.LoadJSON(outputPath)
	if err != nil {
		log.Fatalf("Failed to load JSON: %v", err)
	}

	fmt.Printf("✓ JSON loaded successfully\n")
	fmt.Printf("  Source: %s\n", loaded.Metadata.SourceFile)
	fmt.Printf("  Streams: %d\n", len(loaded.Streams))
	fmt.Printf("  Total Frames: %d\n", loaded.Metadata.TotalFrames)

	for id, stream := range loaded.Streams {
		fmt.Printf("  Stream %d: %s %s -> %s\n", id, stream.Method, stream.Path, stream.Status)
	}
}
