package parser

import (
	"fmt"
	"html"
	"net/url"
	"strings"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// URLEncodedParser parses URL-encoded form data.
type URLEncodedParser struct{}

// NewURLEncodedParser creates a new URLEncoded parser.
func NewURLEncodedParser() *URLEncodedParser {
	return &URLEncodedParser{}
}

// Name returns the parser name.
func (p *URLEncodedParser) Name() string {
	return "urlencoded"
}

// CanParse checks if the frame contains URL-encoded data.
func (p *URLEncodedParser) CanParse(frame *model.Frame) bool {
	// Only parse DATA frames
	if frame.Type != "DATA" {
		return false
	}

	// Check Content-Type header
	contentType := getHeader(frame, "content-type")
	return strings.Contains(strings.ToLower(contentType), "application/x-www-form-urlencoded")
}

// Parse parses the URL-encoded payload.
func (p *URLEncodedParser) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
	values, err := url.ParseQuery(string(frame.RawPayload))
	if err != nil {
		return nil, fmt.Errorf("failed to parse URL-encoded data: %w", err)
	}

	// Convert map[string][]string to map[string]string (take first value)
	data := make(map[string]string)
	for key, vals := range values {
		if len(vals) > 0 {
			data[key] = vals[0]
		}
	}

	if len(data) == 0 {
		return nil, fmt.Errorf("no form fields found")
	}

	return &model.ParsedPayload{
		Type:        "urlencoded",
		Data:        data,
		DisplayHTML: buildFormHTML(data),
	}, nil
}

// buildFormHTML creates HTML representation of form data.
func buildFormHTML(data map[string]string) string {
	var sb strings.Builder

	sb.WriteString(`<div class="form-viewer"><table class="form-table">`)
	sb.WriteString(`<thead><tr><th>Field</th><th>Value</th></tr></thead>`)
	sb.WriteString(`<tbody>`)

	for field, value := range data {
		sb.WriteString(`<tr>`)
		sb.WriteString(fmt.Sprintf(`<td class="form-field">%s</td>`, html.EscapeString(field)))
		sb.WriteString(fmt.Sprintf(`<td class="form-value">%s</td>`, html.EscapeString(value)))
		sb.WriteString(`</tr>`)
	}

	sb.WriteString(`</tbody></table></div>`)

	return sb.String()
}
