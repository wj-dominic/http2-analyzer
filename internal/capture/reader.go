package capture

import (
	"fmt"
	"io"

	"github.com/google/gopacket"
	"github.com/google/gopacket/pcap"
)

// PacketReader reads packets from a PCAP/PCAPNG file.
// It provides an iterator-style interface for streaming packets.
type PacketReader struct {
	handle *pcap.Handle
	source *gopacket.PacketSource
	filter string
}

// NewPacketReader creates a new PacketReader from a PCAP/PCAPNG file.
// 
// Parameters:
//   - path: Path to the PCAP/PCAPNG file
//   - bpfFilter: Optional BPF filter (e.g., "tcp port 443"). Empty string means no filter.
//
// Returns an error if the file cannot be opened or the filter is invalid.
func NewPacketReader(path string, bpfFilter string) (*PacketReader, error) {
	// Open offline PCAP file
	handle, err := pcap.OpenOffline(path)
	if err != nil {
		return nil, fmt.Errorf("opening pcap file: %w", err)
	}

	// Apply BPF filter if provided
	if bpfFilter != "" {
		if err := handle.SetBPFFilter(bpfFilter); err != nil {
			handle.Close()
			return nil, fmt.Errorf("setting BPF filter: %w", err)
		}
	}

	// Create packet source
	source := gopacket.NewPacketSource(handle, handle.LinkType())

	return &PacketReader{
		handle: handle,
		source: source,
		filter: bpfFilter,
	}, nil
}

// NextPacket reads the next packet from the PCAP file.
// Returns io.EOF when there are no more packets.
func (r *PacketReader) NextPacket() (gopacket.Packet, error) {
	packet, err := r.source.NextPacket()
	if err != nil {
		if err == io.EOF {
			return nil, io.EOF
		}
		return nil, fmt.Errorf("reading packet: %w", err)
	}
	return packet, nil
}

// Packets returns a channel of packets for range-based iteration.
// The channel is closed when there are no more packets or an error occurs.
//
// Example:
//   for packet := range reader.Packets() {
//       // process packet
//   }
func (r *PacketReader) Packets() chan gopacket.Packet {
	return r.source.Packets()
}

// Close closes the underlying PCAP handle.
// It's safe to call Close multiple times.
func (r *PacketReader) Close() error {
	if r.handle != nil {
		r.handle.Close()
		r.handle = nil
	}
	return nil
}

// Stats returns capture statistics.
// Returns the number of packets received, dropped, and if-dropped.
func (r *PacketReader) Stats() (*pcap.Stats, error) {
	if r.handle == nil {
		return nil, fmt.Errorf("reader is closed")
	}
	
	stats, err := r.handle.Stats()
	if err != nil {
		return nil, fmt.Errorf("getting stats: %w", err)
	}
	
	return stats, nil
}
