package capture

import (
	"encoding/binary"
	"fmt"
)

// TLS Handshake Types (RFC 8446 Section 4)
const (
	HandshakeTypeClientHello       = 0x01
	HandshakeTypeServerHello       = 0x02
	HandshakeTypeNewSessionTicket  = 0x04
	HandshakeTypeEncryptedExtensions = 0x08
	HandshakeTypeCertificate       = 0x0b
	HandshakeTypeCertificateRequest = 0x0d
	HandshakeTypeCertificateVerify = 0x0f
	HandshakeTypeFinished          = 0x14
)

// HandshakeMessage represents a TLS Handshake message.
type HandshakeMessage struct {
	Type   uint8  // Handshake type (0x01 = ClientHello)
	Length uint32 // 3-byte length (actual message length)
	Data   []byte // Message data
}

// ClientHello represents a parsed TLS ClientHello message.
type ClientHello struct {
	Version            uint16   // Legacy version (0x0303)
	Random             [32]byte // Client Random (32 bytes)
	SessionID          []byte
	CipherSuites       []uint16
	CompressionMethods []byte
	Extensions         []byte
}

// ParseHandshakeMessage parses a TLS Handshake message from a TLS record payload.
// The payload should be from a TLS record with ContentType 0x16 (Handshake).
func ParseHandshakeMessage(payload []byte) (*HandshakeMessage, error) {
	// Handshake message structure:
	// - Type: 1 byte
	// - Length: 3 bytes
	// - Data: variable
	
	if len(payload) < 4 {
		return nil, fmt.Errorf("handshake message too short: need at least 4 bytes, got %d", len(payload))
	}

	msg := &HandshakeMessage{
		Type: payload[0],
	}

	// Length is 3 bytes, big-endian
	msg.Length = uint32(payload[1])<<16 | uint32(payload[2])<<8 | uint32(payload[3])

	// Check if we have the complete message
	if len(payload[4:]) < int(msg.Length) {
		return nil, fmt.Errorf("incomplete handshake message: expected %d bytes, got %d", msg.Length, len(payload[4:]))
	}

	msg.Data = make([]byte, msg.Length)
	copy(msg.Data, payload[4:4+msg.Length])

	return msg, nil
}

// ParseClientHello parses a ClientHello message from handshake data.
func ParseClientHello(data []byte) (*ClientHello, error) {
	// ClientHello structure (RFC 8446 Section 4.1.2):
	// - ProtocolVersion: 2 bytes
	// - Random: 32 bytes
	// - SessionID: 1 byte length + variable
	// - CipherSuites: 2 bytes length + variable
	// - CompressionMethods: 1 byte length + variable
	// - Extensions: 2 bytes length + variable

	if len(data) < 34 {
		return nil, fmt.Errorf("clienthello too short: need at least 34 bytes (version + random), got %d", len(data))
	}

	hello := &ClientHello{}

	// Parse version (2 bytes)
	hello.Version = binary.BigEndian.Uint16(data[0:2])

	// Parse random (32 bytes)
	copy(hello.Random[:], data[2:34])

	offset := 34

	// Parse SessionID (1 byte length + variable)
	if len(data[offset:]) < 1 {
		return nil, fmt.Errorf("clienthello truncated at session_id length")
	}
	sessionIDLen := int(data[offset])
	offset++

	if len(data[offset:]) < sessionIDLen {
		return nil, fmt.Errorf("clienthello truncated at session_id data")
	}
	hello.SessionID = make([]byte, sessionIDLen)
	copy(hello.SessionID, data[offset:offset+sessionIDLen])
	offset += sessionIDLen

	// Parse CipherSuites (2 bytes length + variable)
	if len(data[offset:]) < 2 {
		return nil, fmt.Errorf("clienthello truncated at cipher_suites length")
	}
	cipherSuitesLen := int(binary.BigEndian.Uint16(data[offset : offset+2]))
	offset += 2

	if len(data[offset:]) < cipherSuitesLen {
		return nil, fmt.Errorf("clienthello truncated at cipher_suites data")
	}

	// Parse cipher suites (2 bytes each)
	numSuites := cipherSuitesLen / 2
	hello.CipherSuites = make([]uint16, numSuites)
	for i := 0; i < numSuites; i++ {
		hello.CipherSuites[i] = binary.BigEndian.Uint16(data[offset+i*2 : offset+i*2+2])
	}
	offset += cipherSuitesLen

	// Parse CompressionMethods (1 byte length + variable)
	if len(data[offset:]) < 1 {
		return nil, fmt.Errorf("clienthello truncated at compression_methods length")
	}
	compressionLen := int(data[offset])
	offset++

	if len(data[offset:]) < compressionLen {
		return nil, fmt.Errorf("clienthello truncated at compression_methods data")
	}
	hello.CompressionMethods = make([]byte, compressionLen)
	copy(hello.CompressionMethods, data[offset:offset+compressionLen])
	offset += compressionLen

	// Extensions (remaining data)
	if len(data[offset:]) > 0 {
		hello.Extensions = make([]byte, len(data[offset:]))
		copy(hello.Extensions, data[offset:])
	}

	return hello, nil
}

// ExtractClientRandom extracts the Client Random from a TLS Handshake record payload.
// This is a convenience function that combines ParseHandshakeMessage and ParseClientHello.
func ExtractClientRandom(handshakePayload []byte) ([32]byte, error) {
	var random [32]byte

	// Parse handshake message
	msg, err := ParseHandshakeMessage(handshakePayload)
	if err != nil {
		return random, fmt.Errorf("parsing handshake message: %w", err)
	}

	// Check if it's a ClientHello
	if msg.Type != HandshakeTypeClientHello {
		return random, fmt.Errorf("not a ClientHello: got handshake type 0x%02x", msg.Type)
	}

	// Parse ClientHello
	hello, err := ParseClientHello(msg.Data)
	if err != nil {
		return random, fmt.Errorf("parsing ClientHello: %w", err)
	}

	return hello.Random, nil
}
