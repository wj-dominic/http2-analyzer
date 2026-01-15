// Package parser provides payload parsing capabilities for HTTP/2 frames.
//
// The package implements a strategy pattern where different parsers handle
// different content types (JSON, SSE, cookies, etc.). The Registry coordinates
// parser selection based on frame characteristics.
package parser

import "github.com/wj-dominic/http2-analyzer/internal/model"

// PayloadParser defines the interface for all payload parsers.
//
// Implementations should focus on a specific content type or format.
// The CanParse method determines if the parser can handle a given frame,
// and Parse performs the actual extraction and structuring of data.
type PayloadParser interface {
	// Name returns the parser name (e.g., "json", "sse", "cookie")
	Name() string

	// CanParse checks if this parser can handle the given frame.
	// Implementations should check frame type, headers (Content-Type),
	// and other indicators to determine compatibility.
	CanParse(frame *model.Frame) bool

	// Parse parses the frame payload and returns structured data.
	// The returned ParsedPayload should include:
	// - Type: parser type identifier
	// - Data: structured data (map, slice, string, etc.)
	// - DisplayHTML: optional HTML for visualization
	Parse(frame *model.Frame) (*model.ParsedPayload, error)
}

// getHeader is a helper to safely retrieve header values from a frame.
// Returns empty string if the header doesn't exist.
func getHeader(frame *model.Frame, key string) string {
	if frame.Headers == nil {
		return ""
	}
	return frame.Headers[key]
}
