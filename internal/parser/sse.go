package parser

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// SSEParser parses Server-Sent Events (SSE) payloads.
// SSE format: https://html.spec.whatwg.org/multipage/server-sent-events.html
//
// Example:
//
//	event: message
//	data: {"text":"Hello"}
//
//	event: done
//	data: [DONE]
type SSEParser struct{}

// NewSSEParser creates a new SSE parser.
func NewSSEParser() *SSEParser {
	return &SSEParser{}
}

// Name returns the parser name.
func (p *SSEParser) Name() string {
	return "sse"
}

// CanParse checks if the frame contains SSE data.
func (p *SSEParser) CanParse(frame *model.Frame) bool {
	// Only parse DATA frames
	if frame.Type != "DATA" {
		return false
	}

	// Check Content-Type header
	contentType := getHeader(frame, "content-type")
	return strings.Contains(strings.ToLower(contentType), "text/event-stream")
}

// Parse parses the SSE payload.
func (p *SSEParser) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
	events := []model.SSEEvent{}

	lines := strings.Split(string(frame.RawPayload), "\n")
	currentEvent := &model.SSEEvent{}

	for _, line := range lines {
		line = strings.TrimRight(line, "\r") // Handle CRLF

		if strings.HasPrefix(line, "event:") {
			currentEvent.Event = strings.TrimSpace(line[6:])
		} else if strings.HasPrefix(line, "data:") {
			dataStr := strings.TrimSpace(line[5:])

			// Try to parse as JSON (nested JSON support)
			var jsonData interface{}
			if err := json.Unmarshal([]byte(dataStr), &jsonData); err == nil {
				currentEvent.Data = jsonData
			} else {
				// Not JSON, store as string
				currentEvent.Data = dataStr
			}
		} else if strings.HasPrefix(line, "id:") {
			currentEvent.ID = strings.TrimSpace(line[3:])
		} else if line == "" {
			// Empty line = event complete
			if currentEvent.Event != "" || currentEvent.Data != nil {
				events = append(events, *currentEvent)
			}
			currentEvent = &model.SSEEvent{}
		}
		// Ignore lines starting with ":" (comments)
	}

	// Handle last event if no trailing empty line
	if currentEvent.Event != "" || currentEvent.Data != nil {
		events = append(events, *currentEvent)
	}

	if len(events) == 0 {
		return nil, fmt.Errorf("no SSE events found")
	}

	return &model.ParsedPayload{
		Type:        "sse",
		Data:        events,
		DisplayHTML: buildSSEHTML(events),
	}, nil
}

// buildSSEHTML creates HTML representation of SSE events.
func buildSSEHTML(events []model.SSEEvent) string {
	var sb strings.Builder

	sb.WriteString(`<div class="sse-viewer">`)

	for i, event := range events {
		sb.WriteString(fmt.Sprintf(`<div class="sse-event" data-index="%d">`, i))

		// Event type
		if event.Event != "" {
			sb.WriteString(fmt.Sprintf(`<div class="event-type">Event: <strong>%s</strong></div>`, html.EscapeString(event.Event)))
		}

		// Event ID
		if event.ID != "" {
			sb.WriteString(fmt.Sprintf(`<div class="event-id">ID: %s</div>`, html.EscapeString(event.ID)))
		}

		// Data
		sb.WriteString(`<div class="event-data">`)
		if jsonData, ok := event.Data.(map[string]interface{}); ok {
			// Pretty-print JSON
			pretty, _ := json.MarshalIndent(jsonData, "", "  ")
			sb.WriteString(fmt.Sprintf(`<pre><code class="language-json">%s</code></pre>`, html.EscapeString(string(pretty))))
		} else if jsonArray, ok := event.Data.([]interface{}); ok {
			// Pretty-print JSON array
			pretty, _ := json.MarshalIndent(jsonArray, "", "  ")
			sb.WriteString(fmt.Sprintf(`<pre><code class="language-json">%s</code></pre>`, html.EscapeString(string(pretty))))
		} else {
			// Plain text
			sb.WriteString(fmt.Sprintf(`<div>%s</div>`, html.EscapeString(fmt.Sprintf("%v", event.Data))))
		}
		sb.WriteString(`</div>`)

		sb.WriteString(`</div>`)
	}

	sb.WriteString(`</div>`)

	return sb.String()
}
