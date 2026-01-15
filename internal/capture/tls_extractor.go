package capture

import (
	"encoding/binary"
	"fmt"
)

// TLS ContentType values (RFC 8446)
const (
	ContentTypeChangeCipherSpec = 0x14
	ContentTypeAlert            = 0x15
	ContentTypeHandshake        = 0x16
	ContentTypeApplicationData  = 0x17
)

// TLS Versions
const (
	VersionTLS10 = 0x0301
	VersionTLS11 = 0x0302
	VersionTLS12 = 0x0303
	VersionTLS13 = 0x0303 // TLS 1.3 uses 0x0303 on wire
)

// TLSRecord represents a parsed TLS record.
type TLSRecord struct {
	ContentType uint8  // Type of record (Application Data, Handshake, etc.)
	Version     uint16 // TLS version
	Length      uint16 // Length of the payload
	Payload     []byte // Encrypted or plaintext payload
	SeqNum      uint64 // Sequence number for this record (for nonce calculation)
}

// TLSRecordHeader is the 5-byte TLS record header.
type TLSRecordHeader struct {
	ContentType uint8
	Version     uint16
	Length      uint16
}

// ParseTLSRecordHeader parses the 5-byte TLS record header.
// Returns the header and the number of bytes consumed (always 5 if successful).
func ParseTLSRecordHeader(data []byte) (*TLSRecordHeader, int, error) {
	if len(data) < 5 {
		return nil, 0, fmt.Errorf("insufficient data for TLS record header: need 5 bytes, got %d", len(data))
	}

	header := &TLSRecordHeader{
		ContentType: data[0],
		Version:     binary.BigEndian.Uint16(data[1:3]),
		Length:      binary.BigEndian.Uint16(data[3:5]),
	}

	return header, 5, nil
}

// ParseTLSRecords extracts TLS records from a byte stream.
// Returns all complete TLS records found and the number of bytes consumed.
// Partial records are not returned; caller should buffer remaining data.
func ParseTLSRecords(data []byte, startSeqNum uint64) ([]*TLSRecord, int, error) {
	var records []*TLSRecord
	offset := 0
	seqNum := startSeqNum

	for offset < len(data) {
		// Need at least 5 bytes for header
		if len(data[offset:]) < 5 {
			// Incomplete header, return what we have
			break
		}

		// Parse header
		header, headerLen, err := ParseTLSRecordHeader(data[offset:])
		if err != nil {
			return records, offset, err
		}

		// Check if we have the complete payload
		totalLen := headerLen + int(header.Length)
		if len(data[offset:]) < totalLen {
			// Incomplete record, return what we have
			break
		}

		// Extract payload
		payloadStart := offset + headerLen
		payloadEnd := payloadStart + int(header.Length)
		payload := make([]byte, header.Length)
		copy(payload, data[payloadStart:payloadEnd])

		// Create record
		record := &TLSRecord{
			ContentType: header.ContentType,
			Version:     header.Version,
			Length:      header.Length,
			Payload:     payload,
			SeqNum:      seqNum,
		}

		records = append(records, record)
		offset += totalLen
		seqNum++
	}

	return records, offset, nil
}

// IsApplicationData returns true if this is a TLS Application Data record.
func (r *TLSRecord) IsApplicationData() bool {
	return r.ContentType == ContentTypeApplicationData
}

// IsHandshake returns true if this is a TLS Handshake record.
func (r *TLSRecord) IsHandshake() bool {
	return r.ContentType == ContentTypeHandshake
}

// String returns a string representation of the TLS record.
func (r *TLSRecord) String() string {
	contentTypeStr := "Unknown"
	switch r.ContentType {
	case ContentTypeChangeCipherSpec:
		contentTypeStr = "ChangeCipherSpec"
	case ContentTypeAlert:
		contentTypeStr = "Alert"
	case ContentTypeHandshake:
		contentTypeStr = "Handshake"
	case ContentTypeApplicationData:
		contentTypeStr = "ApplicationData"
	}

	return fmt.Sprintf("TLS Record [Type=%s, Version=0x%04x, Length=%d, SeqNum=%d]",
		contentTypeStr, r.Version, r.Length, r.SeqNum)
}

// TCPStreamKey uniquely identifies a TCP stream (connection).
type TCPStreamKey struct {
	SrcIP   string
	SrcPort uint16
	DstIP   string
	DstPort uint16
}

// String returns a string representation of the stream key.
func (k TCPStreamKey) String() string {
	return fmt.Sprintf("%s:%d->%s:%d", k.SrcIP, k.SrcPort, k.DstIP, k.DstPort)
}

// TCPStream represents a TCP stream for reassembly.
type TCPStream struct {
	Key        TCPStreamKey
	Buffer     []byte // Buffered data waiting to be parsed
	SeqNum     uint64 // Current TLS record sequence number
	PacketSeen int    // Number of packets seen
}

// NewTCPStream creates a new TCP stream.
func NewTCPStream(key TCPStreamKey) *TCPStream {
	return &TCPStream{
		Key:        key,
		Buffer:     make([]byte, 0),
		SeqNum:     0,
		PacketSeen: 0,
	}
}

// AddData adds TCP payload data to the stream buffer.
func (s *TCPStream) AddData(data []byte) {
	s.Buffer = append(s.Buffer, data...)
	s.PacketSeen++
}

// ExtractRecords extracts complete TLS records from the stream buffer.
// Returns extracted records and removes them from the buffer.
func (s *TCPStream) ExtractRecords() ([]*TLSRecord, error) {
	if len(s.Buffer) == 0 {
		return nil, nil
	}

	records, consumed, err := ParseTLSRecords(s.Buffer, s.SeqNum)
	if err != nil {
		return nil, err
	}

	// Update sequence number
	s.SeqNum += uint64(len(records))

	// Remove consumed bytes from buffer
	s.Buffer = s.Buffer[consumed:]

	return records, nil
}

// TLSExtractor manages TLS record extraction from multiple TCP streams.
type TLSExtractor struct {
	streams map[string]*TCPStream
}

// NewTLSExtractor creates a new TLS extractor.
func NewTLSExtractor() *TLSExtractor {
	return &TLSExtractor{
		streams: make(map[string]*TCPStream),
	}
}

// AddTCPPayload adds TCP payload to the appropriate stream.
// Returns any complete TLS records extracted.
func (e *TLSExtractor) AddTCPPayload(key TCPStreamKey, payload []byte) ([]*TLSRecord, error) {
	if len(payload) == 0 {
		return nil, nil
	}

	// Get or create stream
	keyStr := key.String()
	stream, exists := e.streams[keyStr]
	if !exists {
		stream = NewTCPStream(key)
		e.streams[keyStr] = stream
	}

	// Add data to stream
	stream.AddData(payload)

	// Extract complete records
	return stream.ExtractRecords()
}

// StreamCount returns the number of tracked streams.
func (e *TLSExtractor) StreamCount() int {
	return len(e.streams)
}
