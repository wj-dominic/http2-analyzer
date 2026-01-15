package capture

import (
	"encoding/hex"
	"testing"
)

func TestParseTLSRecordHeader(t *testing.T) {
	// Valid TLS 1.3 Application Data header
	data := []byte{
		0x17,       // ContentType: Application Data
		0x03, 0x03, // Version: TLS 1.2/1.3
		0x00, 0x20, // Length: 32 bytes
		// Payload would follow...
	}

	header, consumed, err := ParseTLSRecordHeader(data)
	if err != nil {
		t.Fatalf("ParseTLSRecordHeader failed: %v", err)
	}

	if consumed != 5 {
		t.Errorf("Expected 5 bytes consumed, got %d", consumed)
	}

	if header.ContentType != ContentTypeApplicationData {
		t.Errorf("Expected ContentType 0x17, got 0x%02x", header.ContentType)
	}

	if header.Version != VersionTLS12 {
		t.Errorf("Expected Version 0x0303, got 0x%04x", header.Version)
	}

	if header.Length != 32 {
		t.Errorf("Expected Length 32, got %d", header.Length)
	}
}

func TestParseTLSRecordHeader_InsufficientData(t *testing.T) {
	data := []byte{0x17, 0x03} // Only 2 bytes

	_, _, err := ParseTLSRecordHeader(data)
	if err == nil {
		t.Error("Expected error for insufficient data, got nil")
	}
}

func TestParseTLSRecords_SingleComplete(t *testing.T) {
	// Complete TLS record: 5-byte header + 16-byte payload
	data := []byte{
		0x17,       // Application Data
		0x03, 0x03, // TLS 1.2/1.3
		0x00, 0x10, // Length: 16
		// 16-byte payload
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
	}

	records, consumed, err := ParseTLSRecords(data, 0)
	if err != nil {
		t.Fatalf("ParseTLSRecords failed: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(records))
	}

	if consumed != len(data) {
		t.Errorf("Expected %d bytes consumed, got %d", len(data), consumed)
	}

	record := records[0]
	if record.ContentType != ContentTypeApplicationData {
		t.Errorf("Expected ContentType 0x17, got 0x%02x", record.ContentType)
	}

	if record.Length != 16 {
		t.Errorf("Expected Length 16, got %d", record.Length)
	}

	if record.SeqNum != 0 {
		t.Errorf("Expected SeqNum 0, got %d", record.SeqNum)
	}
}

func TestParseTLSRecords_Multiple(t *testing.T) {
	// Two complete TLS records
	data := []byte{
		// Record 1
		0x17, 0x03, 0x03, 0x00, 0x04, // Header: 4-byte payload
		0xaa, 0xbb, 0xcc, 0xdd, // Payload
		// Record 2
		0x16, 0x03, 0x03, 0x00, 0x03, // Header: 3-byte payload (Handshake)
		0x11, 0x22, 0x33, // Payload
	}

	records, consumed, err := ParseTLSRecords(data, 5)
	if err != nil {
		t.Fatalf("ParseTLSRecords failed: %v", err)
	}

	if len(records) != 2 {
		t.Fatalf("Expected 2 records, got %d", len(records))
	}

	if consumed != len(data) {
		t.Errorf("Expected %d bytes consumed, got %d", len(data), consumed)
	}

	// Check first record
	if records[0].ContentType != ContentTypeApplicationData {
		t.Errorf("Record 0: Expected ApplicationData, got 0x%02x", records[0].ContentType)
	}
	if records[0].SeqNum != 5 {
		t.Errorf("Record 0: Expected SeqNum 5, got %d", records[0].SeqNum)
	}

	// Check second record
	if records[1].ContentType != ContentTypeHandshake {
		t.Errorf("Record 1: Expected Handshake, got 0x%02x", records[1].ContentType)
	}
	if records[1].SeqNum != 6 {
		t.Errorf("Record 1: Expected SeqNum 6, got %d", records[1].SeqNum)
	}
}

func TestParseTLSRecords_IncompleteRecord(t *testing.T) {
	// Header indicates 16-byte payload, but only 8 bytes present
	data := []byte{
		0x17, 0x03, 0x03, 0x00, 0x10, // Header: 16-byte payload expected
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, // Only 8 bytes
	}

	records, consumed, err := ParseTLSRecords(data, 0)
	if err != nil {
		t.Fatalf("ParseTLSRecords failed: %v", err)
	}

	// Should return no records since incomplete
	if len(records) != 0 {
		t.Errorf("Expected 0 records for incomplete data, got %d", len(records))
	}

	// Should not consume any bytes
	if consumed != 0 {
		t.Errorf("Expected 0 bytes consumed, got %d", consumed)
	}
}

func TestTLSRecord_IsApplicationData(t *testing.T) {
	record := &TLSRecord{ContentType: ContentTypeApplicationData}
	if !record.IsApplicationData() {
		t.Error("IsApplicationData should return true")
	}

	record.ContentType = ContentTypeHandshake
	if record.IsApplicationData() {
		t.Error("IsApplicationData should return false for Handshake")
	}
}

func TestTLSRecord_IsHandshake(t *testing.T) {
	record := &TLSRecord{ContentType: ContentTypeHandshake}
	if !record.IsHandshake() {
		t.Error("IsHandshake should return true")
	}

	record.ContentType = ContentTypeApplicationData
	if record.IsHandshake() {
		t.Error("IsHandshake should return false for ApplicationData")
	}
}

func TestTLSRecord_String(t *testing.T) {
	record := &TLSRecord{
		ContentType: ContentTypeApplicationData,
		Version:     VersionTLS13,
		Length:      256,
		SeqNum:      42,
	}

	str := record.String()
	expected := "TLS Record [Type=ApplicationData, Version=0x0303, Length=256, SeqNum=42]"
	if str != expected {
		t.Errorf("Expected:\n%s\nGot:\n%s", expected, str)
	}
}

func TestTCPStreamKey_String(t *testing.T) {
	key := TCPStreamKey{
		SrcIP:   "192.168.1.1",
		SrcPort: 12345,
		DstIP:   "10.0.0.1",
		DstPort: 443,
	}

	str := key.String()
	expected := "192.168.1.1:12345->10.0.0.1:443"
	if str != expected {
		t.Errorf("Expected %s, got %s", expected, str)
	}
}

func TestTCPStream_AddDataAndExtract(t *testing.T) {
	key := TCPStreamKey{SrcIP: "1.2.3.4", SrcPort: 1234, DstIP: "5.6.7.8", DstPort: 443}
	stream := NewTCPStream(key)

	// Add incomplete record first (header only)
	stream.AddData([]byte{0x17, 0x03, 0x03, 0x00, 0x08})

	// Should not extract any records yet
	records, err := stream.ExtractRecords()
	if err != nil {
		t.Fatalf("ExtractRecords failed: %v", err)
	}
	if len(records) != 0 {
		t.Errorf("Expected 0 records from incomplete data, got %d", len(records))
	}

	// Now add the payload
	stream.AddData([]byte{0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08})

	// Should extract complete record
	records, err = stream.ExtractRecords()
	if err != nil {
		t.Fatalf("ExtractRecords failed: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(records))
	}

	if records[0].Length != 8 {
		t.Errorf("Expected payload length 8, got %d", records[0].Length)
	}

	// Buffer should be empty now
	if len(stream.Buffer) != 0 {
		t.Errorf("Expected empty buffer, got %d bytes", len(stream.Buffer))
	}
}

func TestTLSExtractor_AddTCPPayload(t *testing.T) {
	extractor := NewTLSExtractor()

	key := TCPStreamKey{SrcIP: "10.0.0.1", SrcPort: 443, DstIP: "192.168.1.1", DstPort: 54321}

	// Complete TLS record
	payload := []byte{
		0x17, 0x03, 0x03, 0x00, 0x10, // Header: 16-byte payload
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
		0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
	}

	records, err := extractor.AddTCPPayload(key, payload)
	if err != nil {
		t.Fatalf("AddTCPPayload failed: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(records))
	}

	if extractor.StreamCount() != 1 {
		t.Errorf("Expected 1 stream, got %d", extractor.StreamCount())
	}
}

func TestTLSExtractor_MultipleStreams(t *testing.T) {
	extractor := NewTLSExtractor()

	key1 := TCPStreamKey{SrcIP: "1.1.1.1", SrcPort: 1111, DstIP: "2.2.2.2", DstPort: 443}
	key2 := TCPStreamKey{SrcIP: "3.3.3.3", SrcPort: 3333, DstIP: "4.4.4.4", DstPort: 443}

	payload := []byte{0x17, 0x03, 0x03, 0x00, 0x04, 0xaa, 0xbb, 0xcc, 0xdd}

	extractor.AddTCPPayload(key1, payload)
	extractor.AddTCPPayload(key2, payload)

	if extractor.StreamCount() != 2 {
		t.Errorf("Expected 2 streams, got %d", extractor.StreamCount())
	}
}

func TestParseTLSRecords_RealData(t *testing.T) {
	// Simulate real TLS 1.3 Application Data record
	// This is based on actual captured data structure
	realHeader := []byte{
		0x17,       // Application Data
		0x03, 0x03, // TLS 1.2 (wire version for TLS 1.3)
		0x04, 0x72, // Length: 1138 bytes (example)
	}

	// Create a realistic payload (just fill with dummy encrypted data)
	payloadLen := 1138
	payload := make([]byte, payloadLen)
	for i := range payload {
		payload[i] = byte(i % 256)
	}

	fullRecord := append(realHeader, payload...)

	records, consumed, err := ParseTLSRecords(fullRecord, 0)
	if err != nil {
		t.Fatalf("ParseTLSRecords failed: %v", err)
	}

	if len(records) != 1 {
		t.Fatalf("Expected 1 record, got %d", len(records))
	}

	if consumed != len(fullRecord) {
		t.Errorf("Expected %d bytes consumed, got %d", len(fullRecord), consumed)
	}

	record := records[0]
	if record.ContentType != 0x17 {
		t.Errorf("Expected ContentType 0x17, got 0x%02x", record.ContentType)
	}

	if record.Length != uint16(payloadLen) {
		t.Errorf("Expected Length %d, got %d", payloadLen, record.Length)
	}

	t.Logf("Successfully parsed TLS record: %s", record.String())
	t.Logf("Payload (first 32 bytes): %s", hex.EncodeToString(record.Payload[:min(32, len(record.Payload))]))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
