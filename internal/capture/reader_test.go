package capture

import (
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/google/gopacket/layers"
)

func TestNewPacketReader(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	// Skip if PCAP file doesn't exist
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	reader, err := NewPacketReader(pcapPath, "")
	if err != nil {
		t.Fatalf("NewPacketReader failed: %v", err)
	}
	defer reader.Close()

	if reader == nil {
		t.Fatal("NewPacketReader returned nil")
	}

	if reader.handle == nil {
		t.Error("handle is nil")
	}

	if reader.source == nil {
		t.Error("source is nil")
	}
}

func TestNewPacketReader_WithBPFFilter(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	// Test with BPF filter for HTTPS traffic
	reader, err := NewPacketReader(pcapPath, "tcp port 443")
	if err != nil {
		t.Fatalf("NewPacketReader with BPF filter failed: %v", err)
	}
	defer reader.Close()

	if reader.filter != "tcp port 443" {
		t.Errorf("Expected filter 'tcp port 443', got '%s'", reader.filter)
	}
}

func TestNewPacketReader_FileNotFound(t *testing.T) {
	_, err := NewPacketReader("/nonexistent/file.pcap", "")
	if err == nil {
		t.Error("Expected error for non-existent file, got nil")
	}
}

func TestNewPacketReader_InvalidFilter(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	// Test with invalid BPF filter
	_, err := NewPacketReader(pcapPath, "invalid BPF syntax !!!")
	if err == nil {
		t.Error("Expected error for invalid BPF filter, got nil")
	}
}

func TestNextPacket(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	reader, err := NewPacketReader(pcapPath, "tcp port 443")
	if err != nil {
		t.Fatalf("NewPacketReader failed: %v", err)
	}
	defer reader.Close()

	// Read first packet
	packet, err := reader.NextPacket()
	if err != nil {
		t.Fatalf("NextPacket failed: %v", err)
	}

	if packet == nil {
		t.Fatal("NextPacket returned nil packet")
	}

	// Verify packet has network layer
	if packet.NetworkLayer() == nil {
		t.Error("Packet has no network layer")
	}

	// Verify packet has transport layer (should be TCP due to filter)
	if packet.TransportLayer() == nil {
		t.Error("Packet has no transport layer")
	}
}

func TestPackets_ChannelIteration(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	reader, err := NewPacketReader(pcapPath, "tcp port 443")
	if err != nil {
		t.Fatalf("NewPacketReader failed: %v", err)
	}
	defer reader.Close()

	count := 0
	maxPackets := 10 // Only read first 10 packets for speed

	for packet := range reader.Packets() {
		if packet == nil {
			t.Error("Received nil packet from channel")
			break
		}

		count++
		if count >= maxPackets {
			break
		}
	}

	if count == 0 {
		t.Error("No packets read from channel")
	}

	t.Logf("Read %d packets", count)
}

func TestPacketReader_TCPExtraction(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	reader, err := NewPacketReader(pcapPath, "tcp port 443")
	if err != nil {
		t.Fatalf("NewPacketReader failed: %v", err)
	}
	defer reader.Close()

	tcpPackets := 0
	maxPackets := 20

	for packet := range reader.Packets() {
		// Extract TCP layer
		tcpLayer := packet.Layer(layers.LayerTypeTCP)
		if tcpLayer != nil {
			tcp, ok := tcpLayer.(*layers.TCP)
			if !ok {
				t.Error("Failed to cast TCP layer")
				continue
			}

			tcpPackets++

			// Verify TCP port is 443
			if tcp.SrcPort != 443 && tcp.DstPort != 443 {
				t.Errorf("Expected port 443, got src=%d dst=%d", tcp.SrcPort, tcp.DstPort)
			}

			// Check if packet has payload
			if len(tcp.Payload) > 0 {
				t.Logf("TCP packet: src=%d dst=%d, payload=%d bytes", 
					tcp.SrcPort, tcp.DstPort, len(tcp.Payload))
			}
		}

		if tcpPackets >= maxPackets {
			break
		}
	}

	if tcpPackets == 0 {
		t.Error("No TCP packets found")
	}

	t.Logf("Extracted %d TCP packets", tcpPackets)
}

func TestNextPacket_EOF(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	reader, err := NewPacketReader(pcapPath, "tcp port 443")
	if err != nil {
		t.Fatalf("NewPacketReader failed: %v", err)
	}
	defer reader.Close()

	// Read all packets
	count := 0
	for {
		_, err := reader.NextPacket()
		if err == io.EOF {
			break
		}
		if err != nil {
			t.Fatalf("Unexpected error: %v", err)
		}
		count++
		
		// Limit to 1000 packets for test speed
		if count >= 1000 {
			t.Logf("Stopped after %d packets (not EOF)", count)
			return
		}
	}

	t.Logf("Read all %d packets until EOF", count)
}

func TestClose(t *testing.T) {
	pcapPath := filepath.Join("..", "..", "testdata", "chatgpt-req-res.pcapng")
	
	if _, err := os.Stat(pcapPath); os.IsNotExist(err) {
		t.Skip("PCAP file not found, skipping test")
	}

	reader, err := NewPacketReader(pcapPath, "")
	if err != nil {
		t.Fatalf("NewPacketReader failed: %v", err)
	}

	// Close should not error
	if err := reader.Close(); err != nil {
		t.Errorf("Close failed: %v", err)
	}

	// Double close should be safe
	if err := reader.Close(); err != nil {
		t.Errorf("Second Close failed: %v", err)
	}
}
