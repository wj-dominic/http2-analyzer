package parser

import (
	"fmt"
	"testing"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

func TestRegistry_NewRegistry(t *testing.T) {
	registry := NewRegistry()

	if registry.ParserCount() != 5 {
		t.Errorf("Expected 5 parsers, got %d", registry.ParserCount())
	}

	names := registry.ParserNames()
	expectedNames := []string{"json", "sse", "cookie", "urlencoded", "raw"}

	for i, expected := range expectedNames {
		if names[i] != expected {
			t.Errorf("Parser[%d]: expected %s, got %s", i, expected, names[i])
		}
	}
}

func TestRegistry_Parse_JSON(t *testing.T) {
	registry := NewRegistry()

	frame := &model.Frame{
		Type: "DATA",
		Headers: map[string]string{
			"content-type": "application/json",
		},
		RawPayload: []byte(`{"test":"value"}`),
	}

	result, err := registry.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	if result.Type != "json" {
		t.Errorf("Expected type 'json', got '%s'", result.Type)
	}
}

func TestRegistry_Parse_SSE(t *testing.T) {
	registry := NewRegistry()

	frame := &model.Frame{
		Type: "DATA",
		Headers: map[string]string{
			"content-type": "text/event-stream",
		},
		RawPayload: []byte("data: test\n\n"),
	}

	result, err := registry.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	if result.Type != "sse" {
		t.Errorf("Expected type 'sse', got '%s'", result.Type)
	}
}

func TestRegistry_Parse_Cookie(t *testing.T) {
	registry := NewRegistry()

	frame := &model.Frame{
		Type: "HEADERS",
		Headers: map[string]string{
			"cookie": "session=abc123; user=john",
		},
	}

	result, err := registry.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	if result.Type != "cookie" {
		t.Errorf("Expected type 'cookie', got '%s'", result.Type)
	}
}

func TestRegistry_Parse_Fallback(t *testing.T) {
	registry := NewRegistry()

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte{0x01, 0x02, 0x03},
	}

	result, err := registry.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	if result.Type != "raw" {
		t.Errorf("Expected type 'raw' (fallback), got '%s'", result.Type)
	}
}

func TestRegistry_ParseConcurrent(t *testing.T) {
	registry := NewRegistry()

	frames := []*model.Frame{
		{
			GlobalIndex: 1,
			Type:        "DATA",
			Headers:     map[string]string{"content-type": "application/json"},
			RawPayload:  []byte(`{"id":1}`),
		},
		{
			GlobalIndex: 2,
			Type:        "DATA",
			Headers:     map[string]string{"content-type": "text/event-stream"},
			RawPayload:  []byte("data: event1\n\n"),
		},
		{
			GlobalIndex: 3,
			Type:        "HEADERS",
			Headers:     map[string]string{"cookie": "test=value"},
		},
		{
			GlobalIndex: 4,
			Type:        "DATA",
			RawPayload:  []byte{0xFF, 0xFE},
		},
	}

	err := registry.ParseConcurrent(frames)
	if err != nil {
		t.Fatalf("ParseConcurrent() error: %v", err)
	}

	// Check all frames were parsed
	for i, frame := range frames {
		if frame.ParsedPayload == nil {
			t.Errorf("Frame %d: ParsedPayload is nil", i)
		}
	}

	// Verify types
	if frames[0].ParsedPayload.Type != "json" {
		t.Errorf("Frame 0: expected 'json', got '%s'", frames[0].ParsedPayload.Type)
	}
	if frames[1].ParsedPayload.Type != "sse" {
		t.Errorf("Frame 1: expected 'sse', got '%s'", frames[1].ParsedPayload.Type)
	}
	if frames[2].ParsedPayload.Type != "cookie" {
		t.Errorf("Frame 2: expected 'cookie', got '%s'", frames[2].ParsedPayload.Type)
	}
	if frames[3].ParsedPayload.Type != "raw" {
		t.Errorf("Frame 3: expected 'raw', got '%s'", frames[3].ParsedPayload.Type)
	}

	t.Log("✅ Concurrent parsing of 4 frames successful")
}

func TestRegistry_ParseConcurrent_ManyFrames(t *testing.T) {
	registry := NewRegistry()

	// Create 100 frames
	frames := make([]*model.Frame, 100)
	for i := 0; i < 100; i++ {
		frames[i] = &model.Frame{
			GlobalIndex: i,
			Type:        "DATA",
			Headers:     map[string]string{"content-type": "application/json"},
			RawPayload:  []byte(fmt.Sprintf(`{"index":%d}`, i)),
		}
	}

	err := registry.ParseConcurrent(frames)
	if err != nil {
		t.Fatalf("ParseConcurrent() error: %v", err)
	}

	// Verify all parsed
	for i, frame := range frames {
		if frame.ParsedPayload == nil {
			t.Errorf("Frame %d: ParsedPayload is nil", i)
		}
	}

	t.Logf("✅ Concurrent parsing of %d frames successful", len(frames))
}
