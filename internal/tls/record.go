package tls

import (
	"fmt"
)

// TLS 1.3 ContentType values
const (
	ContentTypeAlert          = 0x15
	ContentTypeHandshake      = 0x16
	ContentTypeApplicationData = 0x17
)

// ParseTLSInnerPlaintext extracts the actual content and ContentType from
// decrypted TLS 1.3 record data.
//
// TLS 1.3 encrypts a TLSInnerPlaintext structure:
//
//	struct {
//	    opaque content[TLSPlaintext.length];
//	    ContentType type;
//	    uint8 zeros[length_of_padding];
//	} TLSInnerPlaintext;
//
// The ContentType is at the END of the plaintext (before optional padding zeros).
// This function finds the ContentType by scanning backwards from the end.
func ParseTLSInnerPlaintext(plaintext []byte) (content []byte, contentType uint8, err error) {
	if len(plaintext) == 0 {
		return nil, 0, fmt.Errorf("empty plaintext")
	}

	// Scan backwards to find the ContentType (first non-zero byte from end)
	contentType = 0
	contentEnd := 0

	for i := len(plaintext) - 1; i >= 0; i-- {
		if plaintext[i] != 0 {
			contentType = plaintext[i]
			contentEnd = i
			break
		}
	}

	if contentType == 0 {
		return nil, 0, fmt.Errorf("no ContentType found (all zeros)")
	}

	// Content is everything before the ContentType
	content = plaintext[:contentEnd]

	return content, contentType, nil
}

// ContentTypeName returns a human-readable name for a ContentType value.
func ContentTypeName(contentType uint8) string {
	switch contentType {
	case ContentTypeAlert:
		return "Alert"
	case ContentTypeHandshake:
		return "Handshake"
	case ContentTypeApplicationData:
		return "Application Data"
	default:
		return fmt.Sprintf("Unknown(0x%02x)", contentType)
	}
}
