package parser

import (
	"fmt"
	"html"
	"strings"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// CookieParser parses cookie headers from HEADERS frames.
type CookieParser struct{}

// NewCookieParser creates a new Cookie parser.
func NewCookieParser() *CookieParser {
	return &CookieParser{}
}

// Name returns the parser name.
func (p *CookieParser) Name() string {
	return "cookie"
}

// CanParse checks if the frame contains cookie data.
func (p *CookieParser) CanParse(frame *model.Frame) bool {
	// Only parse HEADERS frames
	if frame.Type != "HEADERS" {
		return false
	}

	// Check if cookie header exists
	cookie := getHeader(frame, "cookie")
	return cookie != ""
}

// Parse parses the cookie header.
func (p *CookieParser) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
	cookieStr := getHeader(frame, "cookie")
	if cookieStr == "" {
		return nil, fmt.Errorf("no cookie header found")
	}

	// Parse cookies: "name1=value1; name2=value2"
	cookies := make(map[string]string)
	pairs := strings.Split(cookieStr, "; ")

	for _, pair := range pairs {
		parts := strings.SplitN(pair, "=", 2)
		if len(parts) == 2 {
			cookies[parts[0]] = parts[1]
		} else if len(parts) == 1 {
			// Cookie without value
			cookies[parts[0]] = ""
		}
	}

	if len(cookies) == 0 {
		return nil, fmt.Errorf("no valid cookies found")
	}

	return &model.ParsedPayload{
		Type:        "cookie",
		Data:        cookies,
		DisplayHTML: buildCookieHTML(cookies),
	}, nil
}

// buildCookieHTML creates HTML representation of cookies.
func buildCookieHTML(cookies map[string]string) string {
	var sb strings.Builder

	sb.WriteString(`<div class="cookie-viewer"><table class="cookie-table">`)
	sb.WriteString(`<thead><tr><th>Name</th><th>Value</th></tr></thead>`)
	sb.WriteString(`<tbody>`)

	for name, value := range cookies {
		sb.WriteString(`<tr>`)
		sb.WriteString(fmt.Sprintf(`<td class="cookie-name">%s</td>`, html.EscapeString(name)))
		sb.WriteString(fmt.Sprintf(`<td class="cookie-value">%s</td>`, html.EscapeString(value)))
		sb.WriteString(`</tr>`)
	}

	sb.WriteString(`</tbody></table></div>`)

	return sb.String()
}
