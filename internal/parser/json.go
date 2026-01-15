package parser

import (
	"encoding/json"
	"fmt"
	"html"
	"strings"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// JSONParser parses JSON payloads from DATA frames.
type JSONParser struct{}

// NewJSONParser creates a new JSON parser.
func NewJSONParser() *JSONParser {
	return &JSONParser{}
}

// Name returns the parser name.
func (p *JSONParser) Name() string {
	return "json"
}

// CanParse checks if the frame contains JSON data.
func (p *JSONParser) CanParse(frame *model.Frame) bool {
	// Only parse DATA frames
	if frame.Type != "DATA" {
		return false
	}

	// Check Content-Type header
	contentType := getHeader(frame, "content-type")
	return strings.Contains(strings.ToLower(contentType), "application/json")
}

// Parse parses the JSON payload.
func (p *JSONParser) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
	var data interface{}

	// Unmarshal JSON
	if err := json.Unmarshal(frame.RawPayload, &data); err != nil {
		return nil, fmt.Errorf("invalid JSON: %w", err)
	}

	// Pretty-print for display
	pretty, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("failed to format JSON: %w", err)
	}

	return &model.ParsedPayload{
		Type:        "json",
		Data:        data,
		DisplayHTML: buildJSONHTML(string(pretty)),
	}, nil
}

// buildJSONHTML creates HTML representation of JSON data.
func buildJSONHTML(prettyJSON string) string {
	escaped := html.EscapeString(prettyJSON)
	return fmt.Sprintf(`<div class="json-viewer"><pre><code class="language-json">%s</code></pre></div>`, escaped)
}
