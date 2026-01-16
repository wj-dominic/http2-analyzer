// Package main implements the HTTP/2 Analyzer CLI tool.
//
// This tool analyzes HTTP/2 traffic from PCAP files and generates
// interactive HTML reports with D3.js visualizations.
//
// Commands:
//   - extract: Parse PCAP file and extract HTTP/2 traffic to JSON
//   - render:  Generate HTML report from JSON capture file
//   - validate: Validate JSON file and show statistics
package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/google/gopacket/layers"
	"github.com/wj-dominic/http2-analyzer/internal/capture"
	"github.com/wj-dominic/http2-analyzer/internal/export"
	"github.com/wj-dominic/http2-analyzer/internal/model"
	"github.com/wj-dominic/http2-analyzer/internal/parser"
	"github.com/wj-dominic/http2-analyzer/internal/protocol/http2"
	"github.com/wj-dominic/http2-analyzer/internal/render"
	"github.com/wj-dominic/http2-analyzer/internal/tls"
)

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}

	command := os.Args[1]
	switch command {
	case "extract":
		if err := runExtract(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "render":
		if err := runRender(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "validate":
		if err := runValidate(os.Args[2:]); err != nil {
			fmt.Fprintf(os.Stderr, "Error: %v\n", err)
			os.Exit(1)
		}
	case "help", "--help", "-h":
		printUsage()
	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n\n", command)
		printUsage()
		os.Exit(1)
	}
}

// printUsage displays the help message for the CLI tool.
func printUsage() {
	fmt.Println(`HTTP/2 Analyzer - Analyze and visualize HTTP/2 traffic

USAGE:
    http2-analyzer <command> [options]

COMMANDS:
    extract     Extract HTTP/2 traffic from PCAP to JSON
    render      Generate HTML report from JSON
    validate    Validate and show statistics for JSON file
    help        Show this help message

EXTRACT:
    http2-analyzer extract [options] <pcap-file>
    
    ⚠️  IMPORTANT: All flags must come BEFORE the PCAP filename!
    
    Options:
        --output, -o <file>     Output JSON file (required)
        --filter, -f <bpf>      BPF filter (default: "tcp port 443")
        --keylog, -k <file>     SSL keylog file for TLS decryption
    
    Examples:
        # Correct ✅
        http2-analyzer extract -o result.json -k sslkey.log capture.pcap
        http2-analyzer extract -o output.json capture.pcap
        
        # Wrong ❌ (flags after PCAP file won't be parsed)
        http2-analyzer extract -o result.json capture.pcap -k sslkey.log

RENDER:
    http2-analyzer render [options] <json-file>
    
    Options:
        --output, -o <file>     Output HTML file (default: report.html)
        --template, -t <file>   Custom template file
    
    Example:
        http2-analyzer render -o report.html result.json

VALIDATE:
    http2-analyzer validate <json-file>
    
    Example:
        http2-analyzer validate result.json

For more information, visit: https://github.com/wj-dominic/http2-analyzer`)
}

// runExtract implements the extract command.
// It reads a PCAP file, parses HTTP/2 frames, and saves to JSON.
func runExtract(args []string) error {
	fs := flag.NewFlagSet("extract", flag.ContinueOnError)
	output := fs.String("output", "", "Output JSON file (required)")
	outputShort := fs.String("o", "", "Output JSON file (short)")
	filter := fs.String("filter", "tcp port 443", "BPF filter")
	filterShort := fs.String("f", "tcp port 443", "BPF filter (short)")
	keylog := fs.String("keylog", "", "SSL keylog file (optional)")
	keylogShort := fs.String("k", "", "SSL keylog file (short)")

	if err := fs.Parse(args); err != nil {
		return err
	}

	// Use short form if provided (check which one was actually set)
	if *outputShort != "" {
		*output = *outputShort
	}
	if *filterShort != "" && *filterShort != "tcp port 443" {
		*filter = *filterShort
	}
	if *keylogShort != "" {
		*keylog = *keylogShort
	}

	// Validate arguments
	if *output == "" {
		return fmt.Errorf("--output is required")
	}
	if fs.NArg() < 1 {
		return fmt.Errorf("PCAP file required\n\nUsage: http2-analyzer extract <pcap-file> --output <json-file>")
	}

	pcapFile := fs.Arg(0)

	// Display configuration
	fmt.Printf("📦 Reading PCAP: %s\n", pcapFile)
	fmt.Printf("   Filter: %s\n", *filter)

	// 1. Initialize TLS decryptor if keylog provided
	var decryptor *tls.Decryptor
	var err error
	if *keylog != "" {
		fmt.Printf("🔑 Loading keylog: %s\n", *keylog)
		decryptor, err = tls.NewDecryptor(*keylog)
		if err != nil {
			return fmt.Errorf("failed to load keylog: %w", err)
		}
		fmt.Printf("   Loaded %d keys\n", decryptor.KeyCount())
	} else {
		fmt.Println("⚠️  No keylog provided - will only parse unencrypted HTTP/2")
	}

	// 2. Open PCAP file
	reader, err := capture.NewPacketReader(pcapFile, *filter)
	if err != nil {
		return fmt.Errorf("failed to open PCAP: %w", err)
	}
	defer reader.Close()

	// 3. Initialize components
	fmt.Println("🔍 Processing packets...")
	tlsExtractor := capture.NewTLSExtractor()
	connTracker := capture.NewConnectionTracker()
	frameParser := http2.NewFrameParser()
	payloadParser := parser.NewRegistry()

	// 4. Create capture structure
	captureData := model.NewCapture()
	captureData.Metadata = model.CaptureMetadata{
		SourceFile:   pcapFile,
		Filter:       *filter,
		CaptureTime:  time.Now(),
		AnalyzedTime: time.Now(),
	}

	// 5. Statistics
	packetCount := 0
	tlsRecordCount := 0
	handshakeCount := 0
	decryptedCount := 0
	errorCount := 0

	// 6. Process packets
	for packet := range reader.Packets() {
		packetCount++

		// Progress indicator
		if packetCount%100 == 0 {
			fmt.Printf("\r   Packets: %d, TLS: %d, Decrypted: %d, HTTP/2 Frames: %d",
				packetCount, tlsRecordCount, decryptedCount, captureData.Metadata.TotalFrames)
		}

		// Extract packet metadata (for frame metadata)
		packetTimestamp := packet.Metadata().Timestamp

		// Extract TCP layer
		tcpLayer := packet.Layer(layers.LayerTypeTCP)
		if tcpLayer == nil {
			continue
		}
		tcp, ok := tcpLayer.(*layers.TCP)
		if !ok || len(tcp.Payload) == 0 {
			continue
		}

		// Get network layer
		networkLayer := packet.NetworkLayer()
		if networkLayer == nil {
			continue
		}

		// Create TCP stream key and extract network info
		srcIP := networkLayer.NetworkFlow().Src().String()
		dstIP := networkLayer.NetworkFlow().Dst().String()
		srcPort := uint16(tcp.SrcPort)
		dstPort := uint16(tcp.DstPort)

		streamKey := capture.TCPStreamKey{
			SrcIP:   srcIP,
			SrcPort: srcPort,
			DstIP:   dstIP,
			DstPort: dstPort,
		}

		// Extract TLS records from TCP payload
		tlsRecords, err := tlsExtractor.AddTCPPayload(streamKey, tcp.Payload)
		if err != nil {
			continue
		}

		tlsRecordCount += len(tlsRecords)

		// Process each TLS record
		for _, record := range tlsRecords {
			// Handle Handshake - extract Client Random
			if record.IsHandshake() {
				clientRandom, err := capture.ExtractClientRandom(record.Payload)
				if err == nil {
					connTracker.RegisterHandshake(streamKey, clientRandom)
					handshakeCount++
				}
				continue
			}

			// Handle Application Data - decrypt if possible
			if !record.IsApplicationData() {
				continue
			}

			// Skip if no decryptor
			if decryptor == nil {
				continue
			}

			// Get Client Random (try both directions)
			lookupKey := streamKey
			if !connTracker.HasHandshake(streamKey) {
				// Try reverse direction
				reverseKey := capture.TCPStreamKey{
					SrcIP:   streamKey.DstIP,
					SrcPort: streamKey.DstPort,
					DstIP:   streamKey.SrcIP,
					DstPort: streamKey.SrcPort,
				}
				if connTracker.HasHandshake(reverseKey) {
					lookupKey = reverseKey
				} else {
					continue
				}
			}

			clientRandom, err := connTracker.GetClientRandom(lookupKey)
			if err != nil {
				continue
			}

			// Determine direction and get appropriate secret
			isServerToClient := streamKey.SrcPort == 443
			var secret []byte
			var seqNum uint64

			if isServerToClient {
				// Server → Client: use SERVER_TRAFFIC_SECRET_0
				secret, err = decryptor.GetSecretByLabel(clientRandom[:], "SERVER_TRAFFIC_SECRET_0")
				if err != nil {
					// Try fallback
					secret, err = decryptor.GetSecret(clientRandom[:])
					if err != nil {
						continue
					}
				}
				seqNum = connTracker.GetServerSeqNum(streamKey)
			} else {
				// Client → Server: use CLIENT_TRAFFIC_SECRET_0
				secret, err = decryptor.GetSecretByLabel(clientRandom[:], "CLIENT_TRAFFIC_SECRET_0")
				if err != nil {
					secret, err = decryptor.GetSecret(clientRandom[:])
					if err != nil {
						continue
					}
				}
				seqNum = connTracker.GetClientSeqNum(lookupKey)
			}

			// Derive traffic keys
			key, iv, err := tls.DeriveTrafficKeys(secret, 16)
			if err != nil {
				errorCount++
				continue
			}

			// Compute nonce
			nonce := tls.ComputeNonce(iv, seqNum)

			// Build additional data
			ad := make([]byte, 5)
			ad[0] = record.ContentType
			ad[1] = byte(record.Version >> 8)
			ad[2] = byte(record.Version)
			ad[3] = byte(record.Length >> 8)
			ad[4] = byte(record.Length)

			// Decrypt
			plaintext, err := tls.DecryptAESGCM(key, nonce, record.Payload, ad)
			if err != nil {
				errorCount++
				// DO NOT increment sequence on decryption failure
				// Only failed decryptions should not advance the counter
				continue
			}

			// Parse TLS InnerPlaintext
			content, contentType, err := tls.ParseTLSInnerPlaintext(plaintext)
			if err != nil {
				// Parsing failed but decryption succeeded - increment SeqNum
				if isServerToClient {
					connTracker.IncrementServerSeqNum(streamKey)
				} else {
					connTracker.IncrementClientSeqNum(lookupKey)
				}
				continue
			}

			// Successfully decrypted and parsed - increment SeqNum regardless of ContentType
			if isServerToClient {
				connTracker.IncrementServerSeqNum(streamKey)
			} else {
				connTracker.IncrementClientSeqNum(lookupKey)
			}

			// Only process Application Data
			if contentType != capture.ContentTypeApplicationData {
				continue
			}

			decryptedCount++

			// Parse HTTP/2 frames from decrypted content
			frames, _, err := frameParser.ParseFrames(content)
			if err != nil || len(frames) == 0 {
				continue
			}

			// Add frames to streams with metadata
			for _, frame := range frames {
				streamID := frame.StreamID
				stream, exists := captureData.Streams[streamID]
				if !exists {
					stream = model.NewStream(streamID)
					captureData.Streams[streamID] = stream
				}

				// Set frame metadata from packet
				frame.Timestamp = packetTimestamp
				frame.SrcIP = srcIP
				frame.DstIP = dstIP
				frame.SrcPort = int(srcPort)
				frame.DstPort = int(dstPort)

				// Parse payload
				if len(frame.RawPayload) > 0 {
					_, _ = payloadParser.Parse(frame)
				}

				stream.AddFrame(frame)
				captureData.Metadata.TotalFrames++
			}
		}
	}

	fmt.Printf("\r   Packets: %d, TLS: %d, Decrypted: %d, HTTP/2 Frames: %d    \n",
		packetCount, tlsRecordCount, decryptedCount, captureData.Metadata.TotalFrames)

	// Update metadata
	captureData.Metadata.TotalPackets = packetCount
	captureData.Metadata.TotalStreams = len(captureData.Streams)

	// Save JSON
	fmt.Printf("💾 Saving to %s...\n", *output)
	if err := export.SaveJSON(captureData, *output); err != nil {
		return fmt.Errorf("failed to save JSON: %w", err)
	}

	// Summary
	fmt.Printf("✅ Extracted %d streams, %d frames from %d packets\n",
		captureData.Metadata.TotalStreams,
		captureData.Metadata.TotalFrames,
		captureData.Metadata.TotalPackets)

	if decryptor != nil {
		fmt.Printf("   🔑 Handshakes: %d\n", handshakeCount)
		fmt.Printf("   🔓 Decrypted: %d TLS records\n", decryptedCount)
		if errorCount > 0 {
			fmt.Printf("   ⚠️  Errors: %d\n", errorCount)
		}
	}

	return nil
}

// runRender implements the render command.
// It loads a JSON capture file and generates an HTML report.
func runRender(args []string) error {
	fs := flag.NewFlagSet("render", flag.ContinueOnError)
	output := fs.String("output", "report.html", "Output HTML file")
	outputShort := fs.String("o", "report.html", "Output HTML file (short)")
	template := fs.String("template", "", "Custom template file")
	templateShort := fs.String("t", "", "Custom template file (short)")

	fs.Parse(args)

	// Use short form if provided
	if *outputShort != "report.html" {
		*output = *outputShort
	}
	if *templateShort != "" {
		*template = *templateShort
	}

	// Validate arguments
	if fs.NArg() < 1 {
		return fmt.Errorf("JSON file required\n\nUsage: http2-analyzer render <json-file> [--output <html-file>]")
	}

	jsonFile := fs.Arg(0)

	// Load JSON (validate it exists and is valid)
	fmt.Printf("📂 Loading %s...\n", jsonFile)
	_, err := export.LoadJSON(jsonFile)
	if err != nil {
		return fmt.Errorf("failed to load JSON: %w", err)
	}

	// Generate HTML
	fmt.Printf("🎨 Generating HTML report...\n")
	config := render.RenderConfig{
		HTMLPath:     *output,
		JSONPath:     jsonFile,
		TemplatePath: *template,
	}

	if err := render.GenerateHTML(config); err != nil {
		return fmt.Errorf("failed to generate HTML: %w", err)
	}

	fmt.Printf("✅ HTML report saved to %s\n", *output)
	fmt.Printf("   Open in browser: xdg-open %s\n", *output)

	return nil
}

// runValidate implements the validate command.
// It loads a JSON file and displays statistics and warnings.
func runValidate(args []string) error {
	if len(args) < 1 {
		return fmt.Errorf("JSON file required\n\nUsage: http2-analyzer validate <json-file>")
	}

	jsonFile := args[0]

	// Load JSON
	fmt.Printf("📂 Loading %s...\n", jsonFile)
	capture, err := export.LoadJSON(jsonFile)
	if err != nil {
		return fmt.Errorf("failed to load JSON: %w", err)
	}

	// Display statistics
	fmt.Println("\n📊 Capture Statistics")
	fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Printf("Source File:   %s\n", capture.Metadata.SourceFile)
	fmt.Printf("Total Streams: %d\n", len(capture.Streams))
	fmt.Printf("Total Frames:  %d\n", capture.Metadata.TotalFrames)
	fmt.Printf("Total Packets: %d\n", capture.Metadata.TotalPackets)

	if len(capture.Streams) > 0 {
		fmt.Println("\n📋 Stream Details")
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")

		for id, stream := range capture.Streams {
			status := "✓"
			if !stream.IsComplete {
				status = "⚠"
			}

			method := stream.Method
			if method == "" {
				method = "N/A"
			}
			path := stream.Path
			if path == "" {
				path = "/"
			}
			statusCode := stream.Status
			if statusCode == "" {
				statusCode = "N/A"
			}

			fmt.Printf("%s Stream %d: %s %s → %s (%d frames, %d bytes)\n",
				status, id, method, path, statusCode,
				len(stream.Frames), stream.TotalBytes)
		}
	}

	// Check for warnings
	incompleteStreams := 0
	emptyStreams := 0

	for _, stream := range capture.Streams {
		if !stream.IsComplete {
			incompleteStreams++
		}
		if len(stream.Frames) == 0 {
			emptyStreams++
		}
	}

	if incompleteStreams > 0 || emptyStreams > 0 {
		fmt.Println("\n⚠️  Warnings")
		fmt.Println("━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
		if incompleteStreams > 0 {
			fmt.Printf("• %d incomplete streams (missing END_STREAM flag)\n", incompleteStreams)
		}
		if emptyStreams > 0 {
			fmt.Printf("• %d empty streams (no frames)\n", emptyStreams)
		}
	}

	fmt.Println("\n✅ Validation complete")

	return nil
}
