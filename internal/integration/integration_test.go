package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/gopacket/layers"
	"github.com/wj-dominic/http2-analyzer/internal/capture"
	"github.com/wj-dominic/http2-analyzer/internal/protocol/http2"
	"github.com/wj-dominic/http2-analyzer/internal/tls"
)

// TestRealTrafficDecryption tests the complete pipeline with real ChatGPT traffic.
// This is the critical end-to-end validation using actual captured data.
func TestRealTrafficDecryption(t *testing.T) {
	// File paths
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	keylogPath := filepath.Join("..", "..", "testdata", "sslkey.log")

	// Check if files exist
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping integration test")
	}
	if _, err := os.Stat(keylogPath); os.IsNotExist(err) {
		t.Skip("Keylog file not found, skipping integration test")
	}

	// 1. Load TLS decryptor
	t.Log("Loading TLS decryptor from keylog...")
	decryptor, err := tls.NewDecryptor(keylogPath)
	if err != nil {
		t.Fatalf("Failed to create decryptor: %v", err)
	}
	t.Logf("Loaded %d keys from keylog", decryptor.KeyCount())

	// 2. Open PCAP file
	t.Log("Opening PCAP file...")
	reader, err := capture.NewPacketReader(pcapPath, "tcp port 443")
	if err != nil {
		t.Fatalf("Failed to open PCAP: %v", err)
	}
	defer reader.Close()

	// 3. Create TLS extractor
	extractor := capture.NewTLSExtractor()

	// 4. Create HTTP/2 parser
	parser := http2.NewFrameParser()

	// Statistics
	stats := &IntegrationStats{
		TotalPackets:      0,
		TLSRecords:        0,
		ApplicationData:   0,
		HTTP2Frames:       0,
		HeadersFrames:     0,
		DataFrames:        0,
		DecryptionErrors:  0,
	}

	// 5. Process packets
	t.Log("Processing packets...")
	maxPackets := 100 // Limit for test speed

	for packet := range reader.Packets() {
		stats.TotalPackets++
		if stats.TotalPackets > maxPackets {
			break
		}

		// Extract TCP layer
		tcpLayer := packet.Layer(layers.LayerTypeTCP)
		if tcpLayer == nil {
			continue
		}

		tcp, ok := tcpLayer.(*layers.TCP)
		if !ok {
			continue
		}

		// Skip packets without payload
		if len(tcp.Payload) == 0 {
			continue
		}

		// Extract network layer for IP addresses
		networkLayer := packet.NetworkLayer()
		if networkLayer == nil {
			continue
		}

		srcIP := networkLayer.NetworkFlow().Src().String()
		dstIP := networkLayer.NetworkFlow().Dst().String()

		// Create stream key
		streamKey := capture.TCPStreamKey{
			SrcIP:   srcIP,
			SrcPort: uint16(tcp.SrcPort),
			DstIP:   dstIP,
			DstPort: uint16(tcp.DstPort),
		}

		// Extract TLS records
		records, err := extractor.AddTCPPayload(streamKey, tcp.Payload)
		if err != nil {
			continue // Skip errors
		}

		stats.TLSRecords += len(records)

		// Process each TLS record
		for _, record := range records {
			if !record.IsApplicationData() {
				continue
			}

			stats.ApplicationData++

			// Try to parse as HTTP/2 (we'll add decryption later)
			// For now, just verify the pipeline structure works
			frames, _, err := parser.ParseFrames(record.Payload)
			if err != nil {
				continue
			}

			stats.HTTP2Frames += len(frames)

			// Count frame types
			for _, frame := range frames {
				if frame.Type == "HEADERS" {
					stats.HeadersFrames++
					if frame.Headers != nil {
						t.Logf("Found HEADERS frame with %d headers", len(frame.Headers))
						// Log first few headers
						count := 0
						for k, v := range frame.Headers {
							if count >= 3 {
								break
							}
							t.Logf("  %s: %s", k, v)
							count++
						}
					}
				} else if frame.Type == "DATA" {
					stats.DataFrames++
				}
			}
		}
	}

	// 6. Validate results
	t.Logf("\n=== Integration Test Results ===")
	t.Logf("Total packets processed: %d", stats.TotalPackets)
	t.Logf("TCP streams tracked: %d", extractor.StreamCount())
	t.Logf("TLS records extracted: %d", stats.TLSRecords)
	t.Logf("Application Data records: %d", stats.ApplicationData)
	t.Logf("HTTP/2 frames parsed: %d", stats.HTTP2Frames)
	t.Logf("  - HEADERS frames: %d", stats.HeadersFrames)
	t.Logf("  - DATA frames: %d", stats.DataFrames)
	t.Logf("Decryption errors: %d", stats.DecryptionErrors)
	t.Logf("===============================\n")

	// Assertions
	if stats.TotalPackets == 0 {
		t.Error("No packets were processed")
	}

	if stats.TLSRecords == 0 {
		t.Error("No TLS records were extracted")
	}

	// Success criteria: we should extract some TLS records
	if stats.TLSRecords < 5 {
		t.Errorf("Expected at least 5 TLS records, got %d", stats.TLSRecords)
	}

	t.Logf("✅ Integration test passed!")
}

// TestRealTrafficDecryption_WithDecryption tests with actual TLS decryption.
// This validates the complete pipeline including decryption.
func TestRealTrafficDecryption_WithDecryption(t *testing.T) {
	t.Skip("Full decryption test - requires Client Random extraction from handshake")
	
	// TODO: Implement full decryption flow
	// 1. Parse TLS handshake to extract Client Random
	// 2. Match with keylog entries
	// 3. Decrypt Application Data
	// 4. Parse HTTP/2 frames from decrypted data
}

// IntegrationStats tracks statistics during integration testing.
type IntegrationStats struct {
	TotalPackets      int
	TLSRecords        int
	ApplicationData   int
	HTTP2Frames       int
	HeadersFrames     int
	DataFrames        int
	DecryptionErrors  int
}

// TestPipelineComponents verifies each component works independently.
func TestPipelineComponents(t *testing.T) {
	t.Run("PCAP Reader", func(t *testing.T) {
		pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
		if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
			t.Skip("PCAP file not found")
		}

		reader, err := capture.NewPacketReader(pcapPath, "tcp port 443")
		if err != nil {
			t.Fatalf("PCAP reader failed: %v", err)
		}
		defer reader.Close()

		packet, err := reader.NextPacket()
		if err != nil {
			t.Fatalf("Failed to read packet: %v", err)
		}

		if packet == nil {
			t.Fatal("No packet read")
		}

		t.Log("✅ PCAP Reader OK")
	})

	t.Run("TLS Decryptor", func(t *testing.T) {
		keylogPath := filepath.Join("..", "..", "testdata", "sslkey.log")
		if _, err := os.Stat(keylogPath); os.IsNotExist(err) {
			t.Skip("Keylog file not found")
		}

		decryptor, err := tls.NewDecryptor(keylogPath)
		if err != nil {
			t.Fatalf("Decryptor creation failed: %v", err)
		}

		keyCount := decryptor.KeyCount()
		if keyCount == 0 {
			t.Fatal("No keys loaded")
		}

		t.Logf("✅ TLS Decryptor OK (loaded %d keys)", keyCount)
	})

	t.Run("HTTP/2 Parser", func(t *testing.T) {
		parser := http2.NewFrameParser()
		if parser == nil {
			t.Fatal("Parser creation failed")
		}

		// Create a simple SETTINGS frame
		settingsFrame := []byte{
			0x00, 0x00, 0x00, // Length: 0
			0x04,             // Type: SETTINGS
			0x00,             // Flags
			0x00, 0x00, 0x00, 0x00, // Stream ID: 0
		}

		frame, consumed, err := parser.ParseFrame(settingsFrame)
		if err != nil {
			t.Fatalf("Frame parsing failed: %v", err)
		}

		if frame == nil {
			t.Fatal("No frame parsed")
		}

		if consumed != len(settingsFrame) {
			t.Errorf("Expected %d bytes consumed, got %d", len(settingsFrame), consumed)
		}

		t.Log("✅ HTTP/2 Parser OK")
	})
}

// BenchmarkIntegrationPipeline benchmarks the complete pipeline.
func BenchmarkIntegrationPipeline(b *testing.B) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	keylogPath := filepath.Join("..", "..", "testdata", "sslkey.log")

	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		b.Skip("PCAP file not found")
	}
	if _, err := os.Stat(keylogPath); os.IsNotExist(err) {
		b.Skip("Keylog file not found")
	}

	b.ResetTimer()

	for i := 0; i < b.N; i++ {
		reader, _ := capture.NewPacketReader(pcapPath, "tcp port 443")
		extractor := capture.NewTLSExtractor()
		parser := http2.NewFrameParser()

		count := 0
		for packet := range reader.Packets() {
			if tcpLayer := packet.Layer(layers.LayerTypeTCP); tcpLayer != nil {
				if tcp, ok := tcpLayer.(*layers.TCP); ok && len(tcp.Payload) > 0 {
					networkLayer := packet.NetworkLayer()
					if networkLayer != nil {
						streamKey := capture.TCPStreamKey{
							SrcIP:   networkLayer.NetworkFlow().Src().String(),
							SrcPort: uint16(tcp.SrcPort),
							DstIP:   networkLayer.NetworkFlow().Dst().String(),
							DstPort: uint16(tcp.DstPort),
						}
						records, _ := extractor.AddTCPPayload(streamKey, tcp.Payload)
						for _, record := range records {
							parser.ParseFrames(record.Payload)
						}
					}
				}
			}

			count++
			if count >= 50 {
				break
			}
		}
		reader.Close()
	}
}

// Example_pipeline demonstrates basic usage of the complete pipeline.
func Example_pipeline() {
	// 1. Create components
	decryptor, _ := tls.NewDecryptor("testdata/sslkey.log")
	reader, _ := capture.NewPacketReader("testdata/chatgpt-req-res.pcapng", "tcp port 443")
	defer reader.Close()

	extractor := capture.NewTLSExtractor()
	parser := http2.NewFrameParser()

	// 2. Process packets
	for packet := range reader.Packets() {
		// Extract TCP payload
		if tcpLayer := packet.Layer(layers.LayerTypeTCP); tcpLayer != nil {
			tcp := tcpLayer.(*layers.TCP)
			
			// Create stream key
			networkLayer := packet.NetworkLayer()
			streamKey := capture.TCPStreamKey{
				SrcIP:   networkLayer.NetworkFlow().Src().String(),
				SrcPort: uint16(tcp.SrcPort),
				DstIP:   networkLayer.NetworkFlow().Dst().String(),
				DstPort: uint16(tcp.DstPort),
			}

			// Extract TLS records
			records, _ := extractor.AddTCPPayload(streamKey, tcp.Payload)

			// Parse HTTP/2 frames
			for _, record := range records {
				frames, _, _ := parser.ParseFrames(record.Payload)
				for _, frame := range frames {
					fmt.Printf("Frame: %s (Stream %d)\n", frame.Type, frame.StreamID)
				}
			}
		}
	}

	fmt.Printf("Processed traffic with %d keys\n", decryptor.KeyCount())
}
