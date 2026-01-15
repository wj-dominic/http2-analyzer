package parser

import (
	"fmt"
	"sync"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// Registry coordinates multiple payload parsers.
// Parsers are tried in order until one matches (CanParse returns true).
type Registry struct {
	parsers []PayloadParser
}

// NewRegistry creates a new parser registry with all parsers.
// Parsers are ordered by priority: JSON, SSE, Cookie, URLEncoded, Raw (fallback).
func NewRegistry() *Registry {
	return &Registry{
		parsers: []PayloadParser{
			NewJSONParser(),
			NewSSEParser(),
			NewCookieParser(),
			NewURLEncodedParser(),
			NewRawParser(), // Always last (fallback)
		},
	}
}

// Parse finds an appropriate parser and parses the frame.
// Returns the first successful parse result.
func (r *Registry) Parse(frame *model.Frame) (*model.ParsedPayload, error) {
	for _, parser := range r.parsers {
		if parser.CanParse(frame) {
			return parser.Parse(frame)
		}
	}

	// Should never reach here (RawParser always matches)
	return nil, fmt.Errorf("no parser found for frame")
}

// ParseConcurrent parses multiple frames concurrently.
// Each frame's ParsedPayload is set in-place.
func (r *Registry) ParseConcurrent(frames []*model.Frame) error {
	var wg sync.WaitGroup
	errChan := make(chan error, len(frames))

	for _, frame := range frames {
		wg.Add(1)
		go func(f *model.Frame) {
			defer wg.Done()

			parsed, err := r.Parse(f)
			if err != nil {
				errChan <- fmt.Errorf("frame %d: %w", f.GlobalIndex, err)
				return
			}

			f.ParsedPayload = parsed
		}(frame)
	}

	wg.Wait()
	close(errChan)

	// Collect errors
	for err := range errChan {
		if err != nil {
			return err
		}
	}

	return nil
}

// ParserCount returns the number of registered parsers.
func (r *Registry) ParserCount() int {
	return len(r.parsers)
}

// ParserNames returns the names of all registered parsers.
func (r *Registry) ParserNames() []string {
	names := make([]string, len(r.parsers))
	for i, parser := range r.parsers {
		names[i] = parser.Name()
	}
	return names
}
