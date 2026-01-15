// Package model defines the core data structures for HTTP/2 traffic analysis.
//
// The model follows a hierarchical structure:
//   - Capture: represents the entire analysis session
//   - Stream: represents a single HTTP/2 stream
//   - Frame: represents a single HTTP/2 frame
//   - ParsedPayload: represents parsed frame payload data
package model

import "time"

// Capture represents the complete analysis result of a PCAP file.
// It contains all extracted HTTP/2 streams and associated metadata.
type Capture struct {
	Metadata CaptureMetadata   `json:"metadata"`
	Streams  map[int]*Stream   `json:"streams"` // Stream ID -> Stream
}

// CaptureMetadata contains metadata about the capture session.
type CaptureMetadata struct {
	SourceFile   string    `json:"source_file"`            // PCAP file path
	Filter       string    `json:"filter,omitempty"`       // Applied BPF filter
	CaptureTime  time.Time `json:"capture_time"`           // When the PCAP was captured
	AnalyzedTime time.Time `json:"analyzed_time"`          // When the analysis was performed
	TotalPackets int       `json:"total_packets"`          // Total number of packets processed
	TotalStreams int       `json:"total_streams"`          // Total number of HTTP/2 streams
	TotalFrames  int       `json:"total_frames"`           // Total number of HTTP/2 frames
}

// Stream represents a single HTTP/2 stream.
// A stream is a bidirectional flow of frames identified by a unique stream ID.
type Stream struct {
	ID              int               `json:"id"`                        // HTTP/2 stream ID
	Frames          []*Frame          `json:"frames"`                    // All frames in this stream
	RequestHeaders  map[string]string `json:"request_headers"`           // Request pseudo-headers (:method, :path, etc.)
	ResponseHeaders map[string]string `json:"response_headers"`          // Response pseudo-headers (:status, etc.)
	Method          string            `json:"method"`                    // HTTP method (from :method)
	Path            string            `json:"path"`                      // Request path (from :path)
	Status          string            `json:"status"`                    // Response status (from :status)
	TotalBytes      int64             `json:"total_bytes"`               // Total bytes transferred in this stream
	StartTime       time.Time         `json:"start_time"`                // Time of first frame
	EndTime         time.Time         `json:"end_time"`                  // Time of last frame
	IsComplete      bool              `json:"is_complete"`               // True if END_STREAM flag was seen
}

// Frame represents a single HTTP/2 frame.
// Each frame belongs to a stream and has a specific type (HEADERS, DATA, etc.).
type Frame struct {
	// Indexing
	GlobalIndex int `json:"global_index"` // Global frame index across all streams
	StreamIndex int `json:"stream_index"` // Frame index within its stream (0-based)

	// HTTP/2 frame information
	Type     string          `json:"type"`               // Frame type (HEADERS, DATA, SETTINGS, etc.)
	StreamID int             `json:"stream_id"`          // Stream ID this frame belongs to
	Flags    map[string]bool `json:"flags"`              // Frame flags (END_STREAM, END_HEADERS, etc.)
	Length   int             `json:"length"`             // Frame payload length

	// Payload
	Headers       map[string]string `json:"headers,omitempty"`        // Decoded HPACK headers (for HEADERS frames)
	RawPayload    []byte            `json:"raw_payload,omitempty"`    // Raw payload bytes
	ParsedPayload *ParsedPayload    `json:"parsed_payload,omitempty"` // Parsed payload (JSON, SSE, etc.)

	// Network information
	Timestamp time.Time `json:"timestamp"` // Frame timestamp
	SrcIP     string    `json:"src_ip"`    // Source IP address
	DstIP     string    `json:"dst_ip"`    // Destination IP address
	SrcPort   int       `json:"src_port"`  // Source port
	DstPort   int       `json:"dst_port"`  // Destination port
}

// ParsedPayload represents a parsed frame payload.
// The Type field indicates which parser was used (json, sse, cookie, raw, etc.).
type ParsedPayload struct {
	Type        string      `json:"type"`         // Parser type (json, sse, cookie, urlencoded, raw)
	Data        interface{} `json:"data"`         // Structured data (type depends on parser)
	DisplayHTML string      `json:"display_html"` // Pre-rendered HTML for display
}

// SSEEvent represents a single Server-Sent Event.
// Used when parsing text/event-stream payloads.
type SSEEvent struct {
	Event string      `json:"event,omitempty"` // Event type (from "event:" field)
	Data  interface{} `json:"data"`            // Event data (from "data:" field, may be JSON)
	ID    string      `json:"id,omitempty"`    // Event ID (from "id:" field)
}

// NewCapture creates a new Capture with initialized maps.
func NewCapture() *Capture {
	return &Capture{
		Streams: make(map[int]*Stream),
	}
}

// NewStream creates a new Stream with the given ID.
func NewStream(id int) *Stream {
	return &Stream{
		ID:              id,
		Frames:          make([]*Frame, 0),
		RequestHeaders:  make(map[string]string),
		ResponseHeaders: make(map[string]string),
	}
}

// AddFrame adds a frame to the stream and updates stream metadata.
func (s *Stream) AddFrame(f *Frame) {
	s.Frames = append(s.Frames, f)
	
	// Update stream metadata
	if len(s.Frames) == 1 {
		s.StartTime = f.Timestamp
	}
	s.EndTime = f.Timestamp
	s.TotalBytes += int64(f.Length)
	
	// Check for END_STREAM flag
	if f.Flags != nil && f.Flags["END_STREAM"] {
		s.IsComplete = true
	}
	
	// Extract pseudo-headers from HEADERS frames
	if f.Type == "HEADERS" && f.Headers != nil {
		if method, ok := f.Headers[":method"]; ok {
			s.Method = method
			s.RequestHeaders[":method"] = method
		}
		if path, ok := f.Headers[":path"]; ok {
			s.Path = path
			s.RequestHeaders[":path"] = path
		}
		if status, ok := f.Headers[":status"]; ok {
			s.Status = status
			s.ResponseHeaders[":status"] = status
		}
		
		// Copy all headers
		for k, v := range f.Headers {
			if k[0] == ':' {
				// Pseudo-header
				if s.Method != "" || k == ":status" {
					s.ResponseHeaders[k] = v
				} else {
					s.RequestHeaders[k] = v
				}
			}
		}
	}
}

// FrameCount returns the number of frames in this stream.
func (s *Stream) FrameCount() int {
	return len(s.Frames)
}

// Duration returns the time duration of this stream.
func (s *Stream) Duration() time.Duration {
	if len(s.Frames) == 0 {
		return 0
	}
	return s.EndTime.Sub(s.StartTime)
}
