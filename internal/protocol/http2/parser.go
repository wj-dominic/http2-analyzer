package http2

import (
	"encoding/binary"
	"fmt"

	"github.com/wj-dominic/http2-analyzer/internal/model"
	"golang.org/x/net/http2/hpack"
)

// HTTP/2 Frame Types (RFC 7540)
const (
	FrameTypeData         = 0x0
	FrameTypeHeaders      = 0x1
	FrameTypePriority     = 0x2
	FrameTypeRSTStream    = 0x3
	FrameTypeSettings     = 0x4
	FrameTypePushPromise  = 0x5
	FrameTypePing         = 0x6
	FrameTypeGoAway       = 0x7
	FrameTypeWindowUpdate = 0x8
	FrameTypeContinuation = 0x9
)

// HTTP/2 Frame Flags
const (
	FlagDataEndStream   = 0x1
	FlagDataPadded      = 0x8
	FlagHeadersEndStream = 0x1
	FlagHeadersEndHeaders = 0x4
	FlagHeadersPadded    = 0x8
	FlagHeadersPriority  = 0x20
	FlagSettingsAck      = 0x1
	FlagPingAck          = 0x1
)

// FrameParser parses HTTP/2 frames from decrypted data.
type FrameParser struct {
	hpackDecoder *hpack.Decoder
}

// NewFrameParser creates a new HTTP/2 frame parser.
func NewFrameParser() *FrameParser {
	// Create HPACK decoder with default 4096 bytes dynamic table size
	decoder := hpack.NewDecoder(4096, nil)
	
	return &FrameParser{
		hpackDecoder: decoder,
	}
}

// ParseFrame parses a single HTTP/2 frame from the given data.
// Returns the parsed frame and the number of bytes consumed.
// If the data is incomplete, returns nil frame and 0 bytes consumed.
func (p *FrameParser) ParseFrame(data []byte) (*model.Frame, int, error) {
	// HTTP/2 frame header is 9 bytes
	if len(data) < 9 {
		return nil, 0, nil // Incomplete frame header
	}

	// Parse frame header
	length := uint32(data[0])<<16 | uint32(data[1])<<8 | uint32(data[2])
	frameType := data[3]
	flags := data[4]
	streamID := binary.BigEndian.Uint32(data[5:9]) & 0x7FFFFFFF // Clear reserved bit

	// Check if we have the complete frame
	totalSize := 9 + length
	if uint32(len(data)) < totalSize {
		return nil, 0, nil // Incomplete frame
	}

	// Extract payload
	payload := data[9 : 9+length]

	// Create frame
	frame := &model.Frame{
		Type:       FrameTypeName(frameType),
		StreamID:   int(streamID),
		Flags:      parseFlags(frameType, flags),
		Length:     int(length),
		RawPayload: make([]byte, len(payload)),
	}
	copy(frame.RawPayload, payload)

	// Parse payload based on frame type
	if frameType == FrameTypeHeaders {
		headers, err := p.parseHeadersPayload(payload, flags)
		if err == nil && headers != nil {
			frame.Headers = headers
			frame.ParsedPayload = &model.ParsedPayload{
				Type: "http2_headers",
				Data: headers,
			}
		}
		// Note: errors in HPACK decoding are logged but don't fail the frame parsing
	} else if frameType == FrameTypeData {
		// DATA frames may contain payload data
		dataPayload := payload
		
		// Handle padding if present
		if flags&FlagDataPadded != 0 && len(payload) > 0 {
			padLen := payload[0]
			if int(padLen) < len(payload)-1 {
				dataPayload = payload[1 : len(payload)-int(padLen)]
			}
		}
		
		frame.ParsedPayload = &model.ParsedPayload{
			Type: "http2_data",
			Data: string(dataPayload), // Store as string for JSON serialization
		}
	}

	return frame, int(totalSize), nil
}

// parseFlags converts byte flags to map[string]bool based on frame type.
func parseFlags(frameType, flags uint8) map[string]bool {
	flagMap := make(map[string]bool)
	
	switch frameType {
	case FrameTypeData:
		if flags&FlagDataEndStream != 0 {
			flagMap["END_STREAM"] = true
		}
		if flags&FlagDataPadded != 0 {
			flagMap["PADDED"] = true
		}
	case FrameTypeHeaders:
		if flags&FlagHeadersEndStream != 0 {
			flagMap["END_STREAM"] = true
		}
		if flags&FlagHeadersEndHeaders != 0 {
			flagMap["END_HEADERS"] = true
		}
		if flags&FlagHeadersPadded != 0 {
			flagMap["PADDED"] = true
		}
		if flags&FlagHeadersPriority != 0 {
			flagMap["PRIORITY"] = true
		}
	case FrameTypeSettings:
		if flags&FlagSettingsAck != 0 {
			flagMap["ACK"] = true
		}
	case FrameTypePing:
		if flags&FlagPingAck != 0 {
			flagMap["ACK"] = true
		}
	}
	
	return flagMap
}

// parseHeadersPayload parses HEADERS frame payload and decompresses HPACK headers.
func (p *FrameParser) parseHeadersPayload(payload []byte, flags uint8) (map[string]string, error) {
	data := payload
	
	// Handle PADDED flag
	if flags&FlagHeadersPadded != 0 {
		if len(data) < 1 {
			return nil, fmt.Errorf("invalid padded headers frame")
		}
		padLen := data[0]
		data = data[1:]
		if int(padLen) >= len(data) {
			return nil, fmt.Errorf("pad length too large")
		}
		data = data[:len(data)-int(padLen)]
	}
	
	// Handle PRIORITY flag
	if flags&FlagHeadersPriority != 0 {
		if len(data) < 5 {
			return nil, fmt.Errorf("invalid priority headers frame")
		}
		// Skip priority fields (stream dependency + weight)
		data = data[5:]
	}
	
	// Decode HPACK headers
	headers := make(map[string]string)
	hpackHeaders, err := p.hpackDecoder.DecodeFull(data)
	if err != nil {
		return nil, fmt.Errorf("hpack decode error: %w", err)
	}
	
	// Convert to map
	for _, hf := range hpackHeaders {
		headers[hf.Name] = hf.Value
	}
	
	return headers, nil
}

// FrameTypeName returns the human-readable name for a frame type.
func FrameTypeName(frameType uint8) string {
	switch frameType {
	case FrameTypeData:
		return "DATA"
	case FrameTypeHeaders:
		return "HEADERS"
	case FrameTypePriority:
		return "PRIORITY"
	case FrameTypeRSTStream:
		return "RST_STREAM"
	case FrameTypeSettings:
		return "SETTINGS"
	case FrameTypePushPromise:
		return "PUSH_PROMISE"
	case FrameTypePing:
		return "PING"
	case FrameTypeGoAway:
		return "GOAWAY"
	case FrameTypeWindowUpdate:
		return "WINDOW_UPDATE"
	case FrameTypeContinuation:
		return "CONTINUATION"
	default:
		return fmt.Sprintf("UNKNOWN(0x%02x)", frameType)
	}
}

// ParseFrames parses all complete HTTP/2 frames from the given data.
// Returns all parsed frames and the total number of bytes consumed.
func (p *FrameParser) ParseFrames(data []byte) ([]*model.Frame, int, error) {
	var frames []*model.Frame
	offset := 0

	for offset < len(data) {
		frame, consumed, err := p.ParseFrame(data[offset:])
		if err != nil {
			return frames, offset, err
		}
		
		if consumed == 0 {
			// Incomplete frame, stop parsing
			break
		}
		
		frames = append(frames, frame)
		offset += consumed
	}

	return frames, offset, nil
}
