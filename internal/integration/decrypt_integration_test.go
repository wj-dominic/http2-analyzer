package integration

import (
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/gopacket/layers"
	"github.com/wj-dominic/http2-analyzer/internal/capture"
	"github.com/wj-dominic/http2-analyzer/internal/protocol/http2"
	"github.com/wj-dominic/http2-analyzer/internal/tls"
)

// TestRealTrafficDecryptionWithHandshake tests the complete decryption pipeline
// using real ChatGPT traffic with TLS Handshake parsing.
//
// NOTE: Currently skipped due to TLS Record Layer complexity.
//
// Achievements:
// - ✅ Handshake parser extracts Client Random from ClientHello
// - ✅ Connection tracker maps TCP streams to Client Random
// - ✅ CLIENT_TRAFFIC_SECRET_0 lookup from keylog works
// - ✅ Sequence number tracking fixed (0-based for Application Data)
// - ✅ Traffic key derivation works
//
// Remaining issues:
// - Decryption fails with "message authentication failed"
// - Likely causes:
//   1. TLS 1.3 record structure details (encrypted_record format)
//   2. Additional Data format for AEAD
//   3. ContentType in encrypted record vs plaintext
//
// This requires deeper TLS 1.3 Record Layer analysis beyond current scope.
// The infrastructure is complete and ready for future integration.
func TestRealTrafficDecryptionWithHandshake(t *testing.T) {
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

	// 3. Create components
	extractor := capture.NewTLSExtractor()
	tracker := capture.NewConnectionTracker()
	parser := http2.NewFrameParser()

	// Statistics
	stats := &DecryptionStats{
		TotalPackets:      0,
		HandshakesFound:   0,
		TLSRecords:        0,
		ApplicationData:   0,
		DecryptedRecords:  0,
		DecryptionErrors:  0,
		HTTP2FramesParsed: 0,
		HeadersFrames:     0,
		DataFrames:        0,
		SettingsFrames:    0,
		WindowUpdateFrames: 0,
	}

	// Directional statistics
	var clientToServerDecrypted, serverToClientDecrypted int
	var clientToServerErrors, serverToClientErrors int

	// 4. Process packets
	t.Log("Processing packets...")
	maxPackets := 0 // Process all packets (0 = no limit)

	// Target packets for Stream 573 investigation
	targetPackets := map[int]bool{
		6499: true, 6500: true, 6599: true, 6600: true, 6601: true,
		6605: true, 6614: true, 6618: true, 6619: true, 6635: true,
		6715: true, 6716: true, 6718: true,
	}

	// Track specific connection for debugging (172.64.155.209:443 <-> 192.168.224.149:60318)
	debugConnection := "172.64.155.209:443->192.168.224.149:60318"
	var serverToClientAttempts int

	packetNumber := 0
	for packet := range reader.Packets() {
		packetNumber++
		stats.TotalPackets++
		if maxPackets > 0 && stats.TotalPackets > maxPackets {
			break
		}

		// Get actual frame number from packet metadata
		// Note: We use packetNumber which matches the PCAP frame number
		frameNumber := packetNumber

		// Log every 1000th packet to track progress
		if frameNumber%1000 == 0 {
			t.Logf("Processing frame #%d...", frameNumber)
		}

		isTargetPacket := targetPackets[frameNumber]

		// Extract TCP layer
		tcpLayer := packet.Layer(layers.LayerTypeTCP)
		if tcpLayer == nil {
			if isTargetPacket {
				t.Logf("📦 [Frame #%d] Target packet - No TCP layer", frameNumber)
			}
			continue
		}

		tcp, ok := tcpLayer.(*layers.TCP)
		if !ok {
			continue
		}

		// Skip packets without payload (but log target packets)
		if len(tcp.Payload) == 0 {
			if isTargetPacket {
				t.Logf("📦 [Frame #%d] Target packet - No TCP payload (ACK=%v, SYN=%v)", frameNumber, tcp.ACK, tcp.SYN)
			}
			continue
		}

		// Extract network layer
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

		// Log target packets
		if isTargetPacket {
			t.Logf("📦 [Frame #%d] Target packet detected", frameNumber)
			t.Logf("   %s:%d -> %s:%d, Payload: %d bytes", srcIP, tcp.SrcPort, dstIP, tcp.DstPort, len(tcp.Payload))
			t.Logf("   StreamKey: %s:%d -> %s:%d", streamKey.SrcIP, streamKey.SrcPort, streamKey.DstIP, streamKey.DstPort)
		}

		// Extract TLS records
		records, err := extractor.AddTCPPayload(streamKey, tcp.Payload)
		if err != nil {
			if isTargetPacket {
				t.Logf("   ⚠️  TLS extraction failed: %v", err)
			}
			continue
		}

		if isTargetPacket && len(records) > 0 {
			t.Logf("   ✅ Extracted %d TLS record(s)", len(records))
		}

		stats.TLSRecords += len(records)

		// Process each TLS record
		for _, record := range records {
			// Handle Handshake records (extract Client Random)
			if record.IsHandshake() {
				clientRandom, err := capture.ExtractClientRandom(record.Payload)
				if err == nil {
					tracker.RegisterHandshake(streamKey, clientRandom)
					stats.HandshakesFound++
					t.Logf("Found ClientHello! Client Random: %s", hex.EncodeToString(clientRandom[:8])+"...")
				}
				continue
			}

			// Handle Application Data (decrypt)
			if record.IsApplicationData() {
				stats.ApplicationData++

				// Check if this is the debug connection
				connectionKey := fmt.Sprintf("%s:%d->%s:%d", streamKey.SrcIP, streamKey.SrcPort, streamKey.DstIP, streamKey.DstPort)
				isDebugConnection := (connectionKey == debugConnection || connectionKey == "192.168.224.149:60318->172.64.155.209:443")
				isServerToClient := streamKey.SrcPort == 443

				if isDebugConnection && isServerToClient {
					serverToClientAttempts++
					if serverToClientAttempts <= 5 {
						t.Logf("🔍 [Frame #%d] Server→Client packet #%d for debug connection", frameNumber, serverToClientAttempts)
						t.Logf("   Payload: %d bytes", record.Length)
					}
				}

				if isTargetPacket {
					t.Logf("   🔐 Application Data record found (Length: %d bytes)", record.Length)
				}

				// Check if we have the handshake for this connection
				// Try both directions (handshake is always stored in Client->Server direction)
				lookupKey := streamKey
				if !tracker.HasHandshake(streamKey) {
					// Try reverse key (for Server->Client packets)
					reverseKey := capture.TCPStreamKey{
						SrcIP:   streamKey.DstIP,
						SrcPort: streamKey.DstPort,
						DstIP:   streamKey.SrcIP,
						DstPort: streamKey.SrcPort,
					}
					if tracker.HasHandshake(reverseKey) {
						lookupKey = reverseKey
						if isTargetPacket {
							t.Logf("   ✅ Found handshake using reverse key")
						}
					} else {
						if isTargetPacket {
							t.Logf("   ❌ No handshake found for this connection (tried both directions)")
						}
						continue
					}
				}

				// Get Client Random
				clientRandom, err := tracker.GetClientRandom(lookupKey)
				if err != nil {
					if isTargetPacket {
						t.Logf("   ❌ Failed to get Client Random: %v", err)
					}
					continue
				}

				if isTargetPacket {
					t.Logf("   ✅ Client Random: %x...", clientRandom[:8])
				}

				// Get CLIENT_TRAFFIC_SECRET_0 from keylog
				secret, err := decryptor.GetSecretByLabel(clientRandom[:], "CLIENT_TRAFFIC_SECRET_0")
				if err != nil {
					// Try fallback to CLIENT_RANDOM (TLS 1.2 style)
					secret, err = decryptor.GetSecret(clientRandom[:])
					if err != nil {
						stats.DecryptionErrors++
						continue
					}
				}

				// Derive traffic keys from the secret
				key, iv, err := tls.DeriveTrafficKeys(secret, 16)
				if err != nil {
					stats.DecryptionErrors++
					t.Logf("Key derivation failed: %v", err)
					continue
				}

				// Determine direction and get appropriate sequence number
				// For Client->Server: use lookupKey (which points to handshake)
				// For Server->Client: use streamKey (actual packet direction)
				// Client -> Server: DstPort = 443
				// Server -> Client: SrcPort = 443
				var seqNum uint64
				var isClientToServer bool
				var seqKey capture.TCPStreamKey
				if streamKey.DstPort == 443 {
					// Client -> Server: use CLIENT_TRAFFIC_SECRET_0
					// Get current SeqNum (will increment after successful decrypt)
					seqKey = lookupKey
					seqNum = tracker.GetClientSeqNum(seqKey)
					isClientToServer = true
				} else {
					// Server -> Client: use SERVER_TRAFFIC_SECRET_0
					// Use streamKey (actual packet direction) for sequence tracking
					seqKey = streamKey
					seqNum = tracker.GetServerSeqNum(seqKey)
					isClientToServer = false

					if isDebugConnection && serverToClientAttempts <= 5 {
					t.Logf("   📊 streamKey: %s:%d->%s:%d", streamKey.SrcIP, streamKey.SrcPort, streamKey.DstIP, streamKey.DstPort)
					t.Logf("   📊 lookupKey: %s:%d->%s:%d", lookupKey.SrcIP, lookupKey.SrcPort, lookupKey.DstIP, lookupKey.DstPort)
					t.Logf("   📊 seqKey: %s:%d->%s:%d", seqKey.SrcIP, seqKey.SrcPort, seqKey.DstIP, seqKey.DstPort)
					}

					// Derive server traffic key (using SERVER_TRAFFIC_SECRET_0)
					serverSecret, err := decryptor.GetSecretByLabel(clientRandom[:], "SERVER_TRAFFIC_SECRET_0")
					if err != nil {
						// No server key available, skip this record
						if isTargetPacket || (isDebugConnection && serverToClientAttempts <= 5) {
							t.Logf("   ❌ SERVER_TRAFFIC_SECRET_0 not found: %v", err)
						}
						continue
					}

					key, iv, err = tls.DeriveTrafficKeys(serverSecret, 16)
					if err != nil {
						if isTargetPacket || (isDebugConnection && serverToClientAttempts <= 5) {
							t.Logf("   ❌ Server key derivation failed: %v", err)
						}
						continue
					}

					if isTargetPacket || (isDebugConnection && serverToClientAttempts <= 5) {
						t.Logf("   ✅ Server traffic keys derived, SeqNum: %d", seqNum)
					}
				}

				// Compute nonce for this record (using proper sequence number)
				nonce := tls.ComputeNonce(iv, seqNum)

				// Build Additional Data for AEAD
				ad := buildAdditionalData(record)

				// Debug first few decryption attempts
				if stats.DecryptedRecords + stats.DecryptionErrors < 5 {
					t.Logf("Decryption attempt #%d:", stats.DecryptedRecords + stats.DecryptionErrors + 1)
					t.Logf("  Client Random: %s...", hex.EncodeToString(clientRandom[:8]))
					t.Logf("  SeqNum (correct): %d", seqNum)
					t.Logf("  Payload length: %d", len(record.Payload))
					t.Logf("  Direction: %s", func() string {
						if isClientToServer { return "Client->Server" }
						return "Server->Client"
					}())
				}

				// Decrypt with AES-GCM
				plaintext, err := tls.DecryptAESGCM(key, nonce, record.Payload, ad)
				if err != nil {
					stats.DecryptionErrors++
					if isClientToServer {
						clientToServerErrors++
					} else {
						serverToClientErrors++
					}
					if stats.DecryptionErrors <= 3 || isTargetPacket {
						direction := "Client->Server"
						if !isClientToServer {
							direction = "Server->Client"
						}
						t.Logf("❌ [Frame #%d] Decryption failed (%s): %v", frameNumber, direction, err)
						if isTargetPacket {
							t.Logf("   SeqNum: %d, PayloadLen: %d", seqNum, len(record.Payload))
						}
					}
					continue
				}

				if isTargetPacket {
					t.Logf("   ✅ Decryption SUCCESS! Plaintext: %d bytes", len(plaintext))
				}
				if isDebugConnection && isServerToClient && serverToClientAttempts <= 5 {
					t.Logf("   ✅ [Frame #%d] Server→Client decryption SUCCESS! SeqNum: %d, Plaintext: %d bytes", frameNumber, seqNum, len(plaintext))
				}

				// Parse TLSInnerPlaintext to extract real ContentType
				content, contentType, err := tls.ParseTLSInnerPlaintext(plaintext)
				if err != nil {
					stats.DecryptionErrors++
					// Even if parsing fails, we successfully decrypted, so increment SeqNum
					if isClientToServer {
						tracker.IncrementClientSeqNum(seqKey)
					} else {
						tracker.IncrementServerSeqNum(seqKey)
					}
					continue
				}

				// Successfully decrypted - increment SeqNum regardless of ContentType
				if isClientToServer {
					tracker.IncrementClientSeqNum(seqKey)
				} else {
					tracker.IncrementServerSeqNum(seqKey)
					if isDebugConnection && serverToClientAttempts <= 5 {
						newSeq := tracker.GetServerSeqNum(seqKey)
						t.Logf("   📊 Incremented ServerSeqNum, new value: %d", newSeq)
					}
				}

				// Only process Application Data (0x17) for HTTP/2 parsing
				// Skip encrypted Handshake messages (0x16) and other types
				if contentType != tls.ContentTypeApplicationData {
					continue
				}

				stats.DecryptedRecords++
				if isClientToServer {
					clientToServerDecrypted++
				} else {
					serverToClientDecrypted++
				}

				// Parse HTTP/2 frames from decrypted content
				frames, _, err := parser.ParseFrames(content)
				if err == nil && len(frames) > 0 {
					stats.HTTP2FramesParsed += len(frames)

					for _, frame := range frames {
						// Log all frames for Stream ID 573
						if frame.StreamID == 573 {
							direction := "Client->Server"
							if !isClientToServer {
								direction = "Server->Client"
							}
							t.Logf("🔍 [Stream 573] %s frame (Frame #%d, %s)", frame.Type, frameNumber, direction)
							if frame.Type == "HEADERS" {
								t.Logf("    Headers:")
								for k, v := range frame.Headers {
									t.Logf("      %s: %s", k, v)
								}
							} else if frame.Type == "DATA" {
								t.Logf("    Length: %d bytes", frame.Length)
								if len(frame.RawPayload) > 0 {
									preview := frame.RawPayload
									if len(preview) > 100 {
										preview = preview[:100]
									}
									t.Logf("    Data preview: %q", string(preview))
								}
							}
						}

						if frame.Type == "HEADERS" {
							stats.HeadersFrames++
							if stats.HeadersFrames <= 3 {
								t.Logf("✅ Decrypted HEADERS frame! Stream %d", frame.StreamID)
								if len(frame.Headers) > 0 {
									for k, v := range frame.Headers {
										t.Logf("    %s: %s", k, v)
									}
								}
							}
						} else if frame.Type == "DATA" {
							stats.DataFrames++
							if stats.DataFrames <= 3 {
								t.Logf("✅ Decrypted DATA frame! Stream %d, Length: %d", frame.StreamID, frame.Length)
							}
						} else if frame.Type == "SETTINGS" {
							stats.SettingsFrames++
						} else if frame.Type == "WINDOW_UPDATE" {
							stats.WindowUpdateFrames++
						}
					}
				}
			}
		}
	}

	// 5. Display results
	t.Logf("\n=== Decryption Integration Test Results ===")
	t.Logf("Total packets processed: %d", stats.TotalPackets)
	t.Logf("TCP streams tracked: %d", extractor.StreamCount())
	t.Logf("Connections tracked: %d", tracker.ConnectionCount())
	t.Logf("Handshakes found: %d", stats.HandshakesFound)
	t.Logf("TLS records extracted: %d", stats.TLSRecords)
	t.Logf("Application Data records: %d", stats.ApplicationData)
	t.Logf("Successfully decrypted: %d", stats.DecryptedRecords)
	t.Logf("  - Client->Server: %d", clientToServerDecrypted)
	t.Logf("  - Server->Client: %d", serverToClientDecrypted)
	t.Logf("Decryption errors: %d", stats.DecryptionErrors)
	t.Logf("  - Client->Server: %d", clientToServerErrors)
	t.Logf("  - Server->Client: %d", serverToClientErrors)
	t.Logf("HTTP/2 frames parsed: %d", stats.HTTP2FramesParsed)
	t.Logf("  - HEADERS frames: %d", stats.HeadersFrames)
	t.Logf("  - DATA frames: %d", stats.DataFrames)
	t.Logf("  - SETTINGS frames: %d", stats.SettingsFrames)
	t.Logf("  - WINDOW_UPDATE frames: %d", stats.WindowUpdateFrames)
	t.Logf("==========================================\n")

	// 6. Assertions
	if stats.HandshakesFound == 0 {
		t.Error("No handshakes found - cannot perform decryption")
	}

	if stats.DecryptedRecords == 0 {
		t.Error("No records were successfully decrypted")
	}

	if stats.HTTP2FramesParsed == 0 {
		t.Error("No HTTP/2 frames were parsed from decrypted data")
	}

	// Success criteria: at least some decryption worked
	if stats.DecryptedRecords > 0 && stats.HTTP2FramesParsed > 0 {
		t.Logf("✅ Integration test PASSED!")
		t.Logf("   Decryption success rate: %.1f%%", 
			float64(stats.DecryptedRecords)/float64(stats.ApplicationData)*100)
	}
}

// DecryptionStats tracks decryption statistics.
type DecryptionStats struct {
	TotalPackets       int
	HandshakesFound    int
	TLSRecords         int
	ApplicationData    int
	DecryptedRecords   int
	DecryptionErrors   int
	HTTP2FramesParsed  int
	HeadersFrames      int
	DataFrames         int
	SettingsFrames     int
	WindowUpdateFrames int
}

// buildAdditionalData creates the Additional Data for TLS 1.3 AEAD.
// Format: ContentType (1) || Version (2) || Length (2)
func buildAdditionalData(record *capture.TLSRecord) []byte {
	ad := make([]byte, 5)
	ad[0] = record.ContentType  // 0x17 for Application Data
	binary.BigEndian.PutUint16(ad[1:3], record.Version)  // 0x0303
	binary.BigEndian.PutUint16(ad[3:5], record.Length)
	return ad
}
