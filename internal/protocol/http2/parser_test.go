package http2

import (
	"bytes"
	"encoding/binary"
	"testing"

	"golang.org/x/net/http2/hpack"
)

func TestNewFrameParser(t *testing.T) {
	parser := NewFrameParser()
	if parser == nil {
		t.Fatal("NewFrameParser returned nil")
	}
	
	if parser.hpackDecoder == nil {
		t.Error("hpackDecoder is nil")
	}
}

func TestParseFrame_DATA(t *testing.T) {
	parser := NewFrameParser()
	
	// Create DATA frame
	payload := []byte("Hello, HTTP/2!")
	frame := makeFrame(FrameTypeData, 0x0, 1, payload)
	
	parsed, consumed, err := parser.ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	
	if consumed != len(frame) {
		t.Errorf("Expected %d bytes consumed, got %d", len(frame), consumed)
	}
	
	if parsed.Type != "DATA" {
		t.Errorf("Expected Type DATA, got %s", parsed.Type)
	}
	
	if parsed.StreamID != 1 {
		t.Errorf("Expected StreamID 1, got %d", parsed.StreamID)
	}
	
	if parsed.ParsedPayload == nil {
		t.Fatal("ParsedPayload is nil")
	}
	
	if parsed.ParsedPayload.Type != "http2_data" {
		t.Errorf("Expected Type http2_data, got %s", parsed.ParsedPayload.Type)
	}
}

func TestParseFrame_HEADERS(t *testing.T) {
	parser := NewFrameParser()
	
	// Create HPACK encoded headers
	var buf bytes.Buffer
	encoder := hpack.NewEncoder(&buf)
	encoder.WriteField(hpack.HeaderField{Name: ":method", Value: "GET"})
	encoder.WriteField(hpack.HeaderField{Name: ":path", Value: "/"})
	encoder.WriteField(hpack.HeaderField{Name: ":scheme", Value: "https"})
	encoder.WriteField(hpack.HeaderField{Name: ":authority", Value: "example.com"})
	
	hpackData := buf.Bytes()
	frame := makeFrame(FrameTypeHeaders, FlagHeadersEndHeaders, 1, hpackData)
	
	parsed, consumed, err := parser.ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	
	if consumed != len(frame) {
		t.Errorf("Expected %d bytes consumed, got %d", len(frame), consumed)
	}
	
	if parsed.Type != "HEADERS" {
		t.Errorf("Expected Type HEADERS, got %s", parsed.Type)
	}
	
	headers := parsed.Headers
	if headers == nil {
		t.Fatal("Headers is nil")
	}
	
	// Check headers
	if headers[":method"] != "GET" {
		t.Errorf("Expected :method=GET, got %s", headers[":method"])
	}
	
	if headers[":path"] != "/" {
		t.Errorf("Expected :path=/, got %s", headers[":path"])
	}
	
	t.Logf("Parsed headers: %v", headers)
}

func TestParseFrame_SETTINGS(t *testing.T) {
	parser := NewFrameParser()
	
	// Create SETTINGS frame (empty payload is valid)
	frame := makeFrame(FrameTypeSettings, 0x0, 0, []byte{})
	
	parsed, consumed, err := parser.ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	
	if consumed != len(frame) {
		t.Errorf("Expected %d bytes consumed, got %d", len(frame), consumed)
	}
	
	if parsed.Type != "SETTINGS" {
		t.Errorf("Expected Type SETTINGS, got %s", parsed.Type)
	}
	
	if parsed.StreamID != 0 {
		t.Errorf("SETTINGS must have StreamID 0, got %d", parsed.StreamID)
	}
}

func TestParseFrame_IncompleteHeader(t *testing.T) {
	parser := NewFrameParser()
	
	// Only 5 bytes (incomplete header)
	data := []byte{0x00, 0x00, 0x10, 0x00, 0x00}
	
	parsed, consumed, err := parser.ParseFrame(data)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	
	if parsed != nil {
		t.Error("Expected nil frame for incomplete header")
	}
	
	if consumed != 0 {
		t.Errorf("Expected 0 bytes consumed, got %d", consumed)
	}
}

func TestParseFrame_IncompletePayload(t *testing.T) {
	parser := NewFrameParser()
	
	// Header indicates 16-byte payload, but only 8 bytes present
	data := []byte{
		0x00, 0x00, 0x10, // Length: 16
		0x00,             // Type: DATA
		0x00,             // Flags
		0x00, 0x00, 0x00, 0x01, // StreamID: 1
		// Only 8 bytes of payload (need 16)
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07,
	}
	
	parsed, consumed, err := parser.ParseFrame(data)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	
	if parsed != nil {
		t.Error("Expected nil frame for incomplete payload")
	}
	
	if consumed != 0 {
		t.Errorf("Expected 0 bytes consumed, got %d", consumed)
	}
}

func TestParseFrames_Multiple(t *testing.T) {
	parser := NewFrameParser()
	
	// Create multiple frames
	frame1 := makeFrame(FrameTypeSettings, 0x0, 0, []byte{})
	frame2 := makeFrame(FrameTypeData, FlagDataEndStream, 1, []byte("test"))
	
	data := append(frame1, frame2...)
	
	frames, consumed, err := parser.ParseFrames(data)
	if err != nil {
		t.Fatalf("ParseFrames failed: %v", err)
	}
	
	if len(frames) != 2 {
		t.Fatalf("Expected 2 frames, got %d", len(frames))
	}
	
	if consumed != len(data) {
		t.Errorf("Expected %d bytes consumed, got %d", len(data), consumed)
	}
	
	// Check first frame
	if frames[0].Type != "SETTINGS" {
		t.Errorf("Frame 0: Expected SETTINGS, got %s", frames[0].Type)
	}
	
	// Check second frame
	if frames[1].Type != "DATA" {
		t.Errorf("Frame 1: Expected DATA, got %s", frames[1].Type)
	}
	
	if !frames[1].Flags["END_STREAM"] {
		t.Error("Frame 1: Expected END_STREAM flag to be true")
	}
}

func TestFrameTypeName(t *testing.T) {
	tests := []struct {
		frameType uint8
		expected  string
	}{
		{FrameTypeData, "DATA"},
		{FrameTypeHeaders, "HEADERS"},
		{FrameTypePriority, "PRIORITY"},
		{FrameTypeRSTStream, "RST_STREAM"},
		{FrameTypeSettings, "SETTINGS"},
		{FrameTypePushPromise, "PUSH_PROMISE"},
		{FrameTypePing, "PING"},
		{FrameTypeGoAway, "GOAWAY"},
		{FrameTypeWindowUpdate, "WINDOW_UPDATE"},
		{FrameTypeContinuation, "CONTINUATION"},
		{0xFF, "UNKNOWN(0xff)"},
	}
	
	for _, tt := range tests {
		got := FrameTypeName(tt.frameType)
		if got != tt.expected {
			t.Errorf("FrameTypeName(0x%02x): expected %s, got %s", 
				tt.frameType, tt.expected, got)
		}
	}
}

func TestParseFrame_DATA_WithPadding(t *testing.T) {
	parser := NewFrameParser()
	
	// DATA frame with padding
	payload := []byte{
		0x05,                   // Pad length: 5
		0x48, 0x65, 0x6c, 0x6c, 0x6f, // "Hello"
		0x00, 0x00, 0x00, 0x00, 0x00, // 5 bytes padding
	}
	
	frame := makeFrame(FrameTypeData, FlagDataPadded, 1, payload)
	
	parsed, _, err := parser.ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	
	if parsed.ParsedPayload == nil {
		t.Fatal("ParsedPayload is nil")
	}
	
	data := parsed.ParsedPayload.Data.(string)
	expected := "Hello"
	
	if data != expected {
		t.Errorf("Expected data %q, got %q", expected, data)
	}
}

func TestParseFrame_HEADERS_WithPriority(t *testing.T) {
	parser := NewFrameParser()
	
	// Create HPACK encoded headers
	var buf bytes.Buffer
	encoder := hpack.NewEncoder(&buf)
	encoder.WriteField(hpack.HeaderField{Name: ":method", Value: "POST"})
	hpackData := buf.Bytes()
	
	// Add priority fields (5 bytes)
	priorityFields := []byte{
		0x00, 0x00, 0x00, 0x03, // Stream dependency: 3
		0x0F, // Weight: 15
	}
	
	payload := append(priorityFields, hpackData...)
	frame := makeFrame(FrameTypeHeaders, FlagHeadersPriority|FlagHeadersEndHeaders, 1, payload)
	
	parsed, _, err := parser.ParseFrame(frame)
	if err != nil {
		t.Fatalf("ParseFrame failed: %v", err)
	}
	
	if parsed.Headers == nil {
		t.Fatal("Headers is nil")
	}
	
	if parsed.Headers[":method"] != "POST" {
		t.Errorf("Expected :method=POST, got %s", parsed.Headers[":method"])
	}
}

// Helper function to create HTTP/2 frame
func makeFrame(frameType, flags uint8, streamID uint32, payload []byte) []byte {
	frame := make([]byte, 9+len(payload))
	
	// Length (3 bytes)
	length := uint32(len(payload))
	frame[0] = byte(length >> 16)
	frame[1] = byte(length >> 8)
	frame[2] = byte(length)
	
	// Type
	frame[3] = frameType
	
	// Flags
	frame[4] = flags
	
	// Stream ID (31 bits, top bit reserved)
	binary.BigEndian.PutUint32(frame[5:9], streamID&0x7FFFFFFF)
	
	// Payload
	copy(frame[9:], payload)
	
	return frame
}
