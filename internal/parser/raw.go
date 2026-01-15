package parser

import (
	"encoding/hex"
	"fmt"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// RawParser is a fallback parser that handles any frame.
// It displays the raw payload as a hex dump.
type RawParser struct{}

// NewRawParser creates a new Raw parser.
func NewRawParser() *RawParser {
	return &RawParser{}
}

// Name returns the parser name.
func (p *RawParser) Name() string {
	return "raw"
}

// CanParse always returns true (fallback parser).
func (p *RawParser) CanParse(frame *model.Frame) bool {
	return true
}

// Parse creates a hex dump of the raw payload.
func (p *RawParser) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
	if len(frame.RawPayload) == 0 {
		return &model.ParsedPayload{
			Type:        "raw",
			Data:        "",
			DisplayHTML: `<div class="raw-viewer"><pre>(empty payload)</pre></div>`,
		}, nil
	}

	// Create hex dump
	hexDump := hex.Dump(frame.RawPayload)

	return &model.ParsedPayload{
		Type:        "raw",
		Data:        hex.EncodeToString(frame.RawPayload),
		DisplayHTML: fmt.Sprintf(`<div class="raw-viewer"><pre>%s</pre></div>`, hexDump),
	}, nil
}
