package parser

import (
	"testing"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

func TestSSEParser_Name(t *testing.T) {
	parser := NewSSEParser()
	if parser.Name() != "sse" {
		t.Errorf("Expected name 'sse', got '%s'", parser.Name())
	}
}

func TestSSEParser_CanParse(t *testing.T) {
	parser := NewSSEParser()

	tests := []struct {
		name  string
		frame *model.Frame
		want  bool
	}{
		{
			name: "SSE DATA frame",
			frame: &model.Frame{
				Type: "DATA",
				Headers: map[string]string{
					"content-type": "text/event-stream",
				},
			},
			want: true,
		},
		{
			name: "SSE with charset",
			frame: &model.Frame{
				Type: "DATA",
				Headers: map[string]string{
					"content-type": "text/event-stream; charset=utf-8",
				},
			},
			want: true,
		},
		{
			name: "Non-DATA frame",
			frame: &model.Frame{
				Type: "HEADERS",
				Headers: map[string]string{
					"content-type": "text/event-stream",
				},
			},
			want: false,
		},
		{
			name: "Non-SSE content-type",
			frame: &model.Frame{
				Type: "DATA",
				Headers: map[string]string{
					"content-type": "application/json",
				},
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.CanParse(tt.frame)
			if got != tt.want {
				t.Errorf("CanParse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestSSEParser_Parse_SimpleEvent(t *testing.T) {
	parser := NewSSEParser()

	payload := `event: message
data: Hello World

`

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte(payload),
	}

	result, err := parser.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	if result.Type != "sse" {
		t.Errorf("Type = %v, want 'sse'", result.Type)
	}

	events, ok := result.Data.([]model.SSEEvent)
	if !ok {
		t.Fatalf("Data is not []SSEEvent")
	}

	if len(events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(events))
	}

	if events[0].Event != "message" {
		t.Errorf("Event = %v, want 'message'", events[0].Event)
	}

	if events[0].Data != "Hello World" {
		t.Errorf("Data = %v, want 'Hello World'", events[0].Data)
	}
}

func TestSSEParser_Parse_NestedJSON(t *testing.T) {
	parser := NewSSEParser()

	payload := `event: update
data: {"text":"Hello","count":42}

`

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte(payload),
	}

	result, err := parser.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	events := result.Data.([]model.SSEEvent)
	if len(events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(events))
	}

	// Check that Data was parsed as JSON
	jsonData, ok := events[0].Data.(map[string]interface{})
	if !ok {
		t.Fatalf("Data was not parsed as JSON: %T", events[0].Data)
	}

	if jsonData["text"] != "Hello" {
		t.Errorf("JSON text = %v, want 'Hello'", jsonData["text"])
	}

	if jsonData["count"] != float64(42) {
		t.Errorf("JSON count = %v, want 42", jsonData["count"])
	}

	t.Logf("DisplayHTML:\n%s", result.DisplayHTML)
}

func TestSSEParser_Parse_MultipleEvents(t *testing.T) {
	parser := NewSSEParser()

	payload := `event: start
data: Begin

event: message
data: {"content":"Hello"}

event: done
data: [DONE]

`

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte(payload),
	}

	result, err := parser.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	events := result.Data.([]model.SSEEvent)
	if len(events) != 3 {
		t.Fatalf("Expected 3 events, got %d", len(events))
	}

	// Event 1: start
	if events[0].Event != "start" {
		t.Errorf("Event[0].Event = %v, want 'start'", events[0].Event)
	}

	// Event 2: message with JSON
	if events[1].Event != "message" {
		t.Errorf("Event[1].Event = %v, want 'message'", events[1].Event)
	}
	jsonData, ok := events[1].Data.(map[string]interface{})
	if !ok {
		t.Error("Event[1].Data should be JSON")
	} else if jsonData["content"] != "Hello" {
		t.Errorf("Event[1].Data.content = %v, want 'Hello'", jsonData["content"])
	}

	// Event 3: done
	if events[2].Event != "done" {
		t.Errorf("Event[2].Event = %v, want 'done'", events[2].Event)
	}
}

func TestSSEParser_Parse_WithID(t *testing.T) {
	parser := NewSSEParser()

	payload := `event: message
id: 123
data: Test

`

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte(payload),
	}

	result, err := parser.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	events := result.Data.([]model.SSEEvent)
	if len(events) != 1 {
		t.Fatalf("Expected 1 event, got %d", len(events))
	}

	if events[0].ID != "123" {
		t.Errorf("ID = %v, want '123'", events[0].ID)
	}
}

func TestSSEParser_Parse_NoEvents(t *testing.T) {
	parser := NewSSEParser()

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte(""),
	}

	_, err := parser.Parse(frame)
	if err == nil {
		t.Error("Parse() expected error for empty payload, got nil")
	}
}

func TestSSEParser_Parse_ChatGPTStyle(t *testing.T) {
	parser := NewSSEParser()

	// Simulated ChatGPT SSE stream
	payload := `data: {"id":"chatcmpl-123","object":"chat.completion.chunk","choices":[{"delta":{"content":"Hello"}}]}

data: {"id":"chatcmpl-123","object":"chat.completion.chunk","choices":[{"delta":{"content":" World"}}]}

data: [DONE]

`

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte(payload),
	}

	result, err := parser.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	events := result.Data.([]model.SSEEvent)
	if len(events) != 3 {
		t.Fatalf("Expected 3 events, got %d", len(events))
	}

	// First chunk
	chunk1, ok := events[0].Data.(map[string]interface{})
	if !ok {
		t.Fatal("Event[0].Data should be JSON")
	}
	if chunk1["id"] != "chatcmpl-123" {
		t.Errorf("Expected id 'chatcmpl-123', got %v", chunk1["id"])
	}

	// Last event should be [DONE] string
	if events[2].Data != "[DONE]" {
		t.Errorf("Last event should be '[DONE]', got %v", events[2].Data)
	}

	t.Logf("✅ ChatGPT-style SSE parsed successfully")
}
