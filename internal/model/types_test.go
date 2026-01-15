package model

import (
	"encoding/json"
	"reflect"
	"testing"
	"time"
)

func TestNewCapture(t *testing.T) {
	capture := NewCapture()
	
	if capture == nil {
		t.Fatal("NewCapture() returned nil")
	}
	
	if capture.Streams == nil {
		t.Error("Streams map not initialized")
	}
	
	if len(capture.Streams) != 0 {
		t.Errorf("Expected empty Streams map, got %d streams", len(capture.Streams))
	}
}

func TestNewStream(t *testing.T) {
	streamID := 42
	stream := NewStream(streamID)
	
	if stream == nil {
		t.Fatal("NewStream() returned nil")
	}
	
	if stream.ID != streamID {
		t.Errorf("Expected stream ID %d, got %d", streamID, stream.ID)
	}
	
	if stream.Frames == nil {
		t.Error("Frames slice not initialized")
	}
	
	if stream.RequestHeaders == nil {
		t.Error("RequestHeaders map not initialized")
	}
	
	if stream.ResponseHeaders == nil {
		t.Error("ResponseHeaders map not initialized")
	}
}

func TestStream_AddFrame(t *testing.T) {
	stream := NewStream(1)
	now := time.Now()
	
	frame := &Frame{
		GlobalIndex: 0,
		StreamIndex: 0,
		Type:        "HEADERS",
		StreamID:    1,
		Flags:       map[string]bool{"END_HEADERS": true},
		Length:      100,
		Headers: map[string]string{
			":method": "GET",
			":path":   "/api/test",
			":scheme": "https",
		},
		Timestamp: now,
	}
	
	stream.AddFrame(frame)
	
	if stream.FrameCount() != 1 {
		t.Errorf("Expected 1 frame, got %d", stream.FrameCount())
	}
	
	if stream.Method != "GET" {
		t.Errorf("Expected method GET, got %s", stream.Method)
	}
	
	if stream.Path != "/api/test" {
		t.Errorf("Expected path /api/test, got %s", stream.Path)
	}
	
	if stream.TotalBytes != 100 {
		t.Errorf("Expected total bytes 100, got %d", stream.TotalBytes)
	}
	
	if stream.StartTime != now {
		t.Error("StartTime not set correctly")
	}
}

func TestStream_AddFrame_EndStream(t *testing.T) {
	stream := NewStream(1)
	
	frame := &Frame{
		GlobalIndex: 0,
		StreamIndex: 0,
		Type:        "DATA",
		StreamID:    1,
		Flags:       map[string]bool{"END_STREAM": true},
		Length:      50,
		Timestamp:   time.Now(),
	}
	
	stream.AddFrame(frame)
	
	if !stream.IsComplete {
		t.Error("Expected IsComplete to be true after END_STREAM flag")
	}
}

func TestStream_Duration(t *testing.T) {
	stream := NewStream(1)
	
	// Empty stream should have 0 duration
	if stream.Duration() != 0 {
		t.Error("Expected 0 duration for empty stream")
	}
	
	start := time.Now()
	end := start.Add(5 * time.Second)
	
	frame1 := &Frame{
		GlobalIndex: 0,
		StreamIndex: 0,
		Type:        "HEADERS",
		StreamID:    1,
		Length:      100,
		Timestamp:   start,
	}
	
	frame2 := &Frame{
		GlobalIndex: 1,
		StreamIndex: 1,
		Type:        "DATA",
		StreamID:    1,
		Length:      200,
		Timestamp:   end,
	}
	
	stream.AddFrame(frame1)
	stream.AddFrame(frame2)
	
	expectedDuration := 5 * time.Second
	if stream.Duration() != expectedDuration {
		t.Errorf("Expected duration %v, got %v", expectedDuration, stream.Duration())
	}
}

func TestCaptureJSONSerialization(t *testing.T) {
	// Create a capture with sample data
	capture := NewCapture()
	capture.Metadata = CaptureMetadata{
		SourceFile:   "test.pcap",
		Filter:       "tcp.port == 443",
		CaptureTime:  time.Date(2026, 1, 15, 12, 0, 0, 0, time.UTC),
		AnalyzedTime: time.Date(2026, 1, 15, 12, 5, 0, 0, time.UTC),
		TotalPackets: 100,
		TotalStreams: 2,
		TotalFrames:  10,
	}
	
	stream := NewStream(1)
	stream.Method = "GET"
	stream.Path = "/api/data"
	stream.Status = "200"
	
	capture.Streams[1] = stream
	
	// Serialize to JSON
	jsonData, err := json.Marshal(capture)
	if err != nil {
		t.Fatalf("Failed to marshal Capture: %v", err)
	}
	
	// Deserialize from JSON
	var decoded Capture
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal Capture: %v", err)
	}
	
	// Verify metadata
	if decoded.Metadata.SourceFile != capture.Metadata.SourceFile {
		t.Errorf("SourceFile mismatch: expected %s, got %s",
			capture.Metadata.SourceFile, decoded.Metadata.SourceFile)
	}
	
	if decoded.Metadata.TotalStreams != capture.Metadata.TotalStreams {
		t.Errorf("TotalStreams mismatch: expected %d, got %d",
			capture.Metadata.TotalStreams, decoded.Metadata.TotalStreams)
	}
	
	// Verify streams
	if len(decoded.Streams) != len(capture.Streams) {
		t.Errorf("Streams count mismatch: expected %d, got %d",
			len(capture.Streams), len(decoded.Streams))
	}
	
	decodedStream := decoded.Streams[1]
	if decodedStream == nil {
		t.Fatal("Stream 1 not found after deserialization")
	}
	
	if decodedStream.Method != stream.Method {
		t.Errorf("Method mismatch: expected %s, got %s", stream.Method, decodedStream.Method)
	}
}

func TestFrameJSONSerialization(t *testing.T) {
	frame := &Frame{
		GlobalIndex: 5,
		StreamIndex: 2,
		Type:        "HEADERS",
		StreamID:    1,
		Flags: map[string]bool{
			"END_STREAM":  false,
			"END_HEADERS": true,
		},
		Length: 256,
		Headers: map[string]string{
			":method": "POST",
			":path":   "/api/upload",
		},
		Timestamp: time.Date(2026, 1, 15, 14, 0, 0, 0, time.UTC),
		SrcIP:     "192.168.1.100",
		DstIP:     "10.0.0.1",
		SrcPort:   54321,
		DstPort:   443,
	}
	
	// Serialize
	jsonData, err := json.Marshal(frame)
	if err != nil {
		t.Fatalf("Failed to marshal Frame: %v", err)
	}
	
	// Deserialize
	var decoded Frame
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal Frame: %v", err)
	}
	
	// Verify fields
	tests := []struct {
		name     string
		expected interface{}
		actual   interface{}
	}{
		{"GlobalIndex", frame.GlobalIndex, decoded.GlobalIndex},
		{"StreamIndex", frame.StreamIndex, decoded.StreamIndex},
		{"Type", frame.Type, decoded.Type},
		{"StreamID", frame.StreamID, decoded.StreamID},
		{"Length", frame.Length, decoded.Length},
		{"SrcIP", frame.SrcIP, decoded.SrcIP},
		{"DstIP", frame.DstIP, decoded.DstIP},
		{"SrcPort", frame.SrcPort, decoded.SrcPort},
		{"DstPort", frame.DstPort, decoded.DstPort},
	}
	
	for _, tt := range tests {
		if !reflect.DeepEqual(tt.expected, tt.actual) {
			t.Errorf("%s mismatch: expected %v, got %v", tt.name, tt.expected, tt.actual)
		}
	}
	
	// Verify flags
	if !reflect.DeepEqual(frame.Flags, decoded.Flags) {
		t.Error("Flags mismatch")
	}
	
	// Verify headers
	if !reflect.DeepEqual(frame.Headers, decoded.Headers) {
		t.Error("Headers mismatch")
	}
}

func TestParsedPayloadJSONSerialization(t *testing.T) {
	payload := &ParsedPayload{
		Type: "json",
		Data: map[string]interface{}{
			"userId": 123,
			"items":  []string{"a", "b", "c"},
		},
		DisplayHTML: "<pre>...</pre>",
	}
	
	jsonData, err := json.Marshal(payload)
	if err != nil {
		t.Fatalf("Failed to marshal ParsedPayload: %v", err)
	}
	
	var decoded ParsedPayload
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal ParsedPayload: %v", err)
	}
	
	if decoded.Type != payload.Type {
		t.Errorf("Type mismatch: expected %s, got %s", payload.Type, decoded.Type)
	}
	
	if decoded.DisplayHTML != payload.DisplayHTML {
		t.Errorf("DisplayHTML mismatch: expected %s, got %s", payload.DisplayHTML, decoded.DisplayHTML)
	}
}

func TestSSEEventJSONSerialization(t *testing.T) {
	event := &SSEEvent{
		Event: "message",
		Data: map[string]interface{}{
			"temp": 23.5,
			"unit": "celsius",
		},
		ID: "event-001",
	}
	
	jsonData, err := json.Marshal(event)
	if err != nil {
		t.Fatalf("Failed to marshal SSEEvent: %v", err)
	}
	
	var decoded SSEEvent
	err = json.Unmarshal(jsonData, &decoded)
	if err != nil {
		t.Fatalf("Failed to unmarshal SSEEvent: %v", err)
	}
	
	if decoded.Event != event.Event {
		t.Errorf("Event mismatch: expected %s, got %s", event.Event, decoded.Event)
	}
	
	if decoded.ID != event.ID {
		t.Errorf("ID mismatch: expected %s, got %s", event.ID, decoded.ID)
	}
}
