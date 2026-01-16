package tls

import (
	"bytes"
	"testing"
)

func TestParseTLSInnerPlaintext_NoPadding(t *testing.T) {
	// Content + ContentType (no padding)
	plaintext := []byte("Hello World\x17")

	content, ct, err := ParseTLSInnerPlaintext(plaintext)
	if err != nil {
		t.Fatalf("ParseTLSInnerPlaintext failed: %v", err)
	}

	if string(content) != "Hello World" {
		t.Errorf("Content = %q, want %q", string(content), "Hello World")
	}

	if ct != ContentTypeApplicationData {
		t.Errorf("ContentType = 0x%02x, want 0x%02x", ct, ContentTypeApplicationData)
	}
}

func TestParseTLSInnerPlaintext_WithPadding(t *testing.T) {
	// Content + ContentType + padding zeros
	plaintext := []byte("Data\x17\x00\x00\x00")

	content, ct, err := ParseTLSInnerPlaintext(plaintext)
	if err != nil {
		t.Fatalf("ParseTLSInnerPlaintext failed: %v", err)
	}

	if string(content) != "Data" {
		t.Errorf("Content = %q, want %q", string(content), "Data")
	}

	if ct != ContentTypeApplicationData {
		t.Errorf("ContentType = 0x%02x, want 0x%02x", ct, ContentTypeApplicationData)
	}
}

func TestParseTLSInnerPlaintext_HandshakeType(t *testing.T) {
	plaintext := []byte("Handshake data\x16")

	content, ct, err := ParseTLSInnerPlaintext(plaintext)
	if err != nil {
		t.Fatalf("ParseTLSInnerPlaintext failed: %v", err)
	}

	if string(content) != "Handshake data" {
		t.Errorf("Content = %q, want %q", string(content), "Handshake data")
	}

	if ct != ContentTypeHandshake {
		t.Errorf("ContentType = 0x%02x, want 0x%02x", ct, ContentTypeHandshake)
	}
}

func TestParseTLSInnerPlaintext_LongPadding(t *testing.T) {
	// 100 bytes of padding
	padding := bytes.Repeat([]byte{0x00}, 100)
	plaintext := append([]byte("Test\x17"), padding...)

	content, ct, err := ParseTLSInnerPlaintext(plaintext)
	if err != nil {
		t.Fatalf("ParseTLSInnerPlaintext failed: %v", err)
	}

	if string(content) != "Test" {
		t.Errorf("Content = %q, want %q", string(content), "Test")
	}

	if ct != ContentTypeApplicationData {
		t.Errorf("ContentType = 0x%02x, want 0x%02x", ct, ContentTypeApplicationData)
	}
}

func TestParseTLSInnerPlaintext_EmptyContent(t *testing.T) {
	// Only ContentType, no actual content
	plaintext := []byte("\x17")

	content, ct, err := ParseTLSInnerPlaintext(plaintext)
	if err != nil {
		t.Fatalf("ParseTLSInnerPlaintext failed: %v", err)
	}

	if len(content) != 0 {
		t.Errorf("Content length = %d, want 0", len(content))
	}

	if ct != ContentTypeApplicationData {
		t.Errorf("ContentType = 0x%02x, want 0x%02x", ct, ContentTypeApplicationData)
	}
}

func TestParseTLSInnerPlaintext_Empty(t *testing.T) {
	plaintext := []byte{}

	_, _, err := ParseTLSInnerPlaintext(plaintext)
	if err == nil {
		t.Error("Expected error for empty plaintext, got nil")
	}
}

func TestParseTLSInnerPlaintext_AllZeros(t *testing.T) {
	plaintext := []byte{0x00, 0x00, 0x00, 0x00}

	_, _, err := ParseTLSInnerPlaintext(plaintext)
	if err == nil {
		t.Error("Expected error for all-zero plaintext, got nil")
	}
}

func TestContentTypeName(t *testing.T) {
	tests := []struct {
		ct   uint8
		want string
	}{
		{ContentTypeAlert, "Alert"},
		{ContentTypeHandshake, "Handshake"},
		{ContentTypeApplicationData, "Application Data"},
		{0xFF, "Unknown(0xff)"},
	}

	for _, tt := range tests {
		got := ContentTypeName(tt.ct)
		if got != tt.want {
			t.Errorf("ContentTypeName(0x%02x) = %q, want %q", tt.ct, got, tt.want)
		}
	}
}

func TestParseTLSInnerPlaintext_BinaryContent(t *testing.T) {
	// Binary data with null bytes in content (only trailing zeros should be removed)
	content := []byte{0x00, 0x01, 0x00, 0x02, 0xFF}
	plaintext := append(content, ContentTypeApplicationData)
	plaintext = append(plaintext, 0x00, 0x00) // padding

	parsedContent, ct, err := ParseTLSInnerPlaintext(plaintext)
	if err != nil {
		t.Fatalf("ParseTLSInnerPlaintext failed: %v", err)
	}

	if !bytes.Equal(parsedContent, content) {
		t.Errorf("Content = %v, want %v", parsedContent, content)
	}

	if ct != ContentTypeApplicationData {
		t.Errorf("ContentType = 0x%02x, want 0x%02x", ct, ContentTypeApplicationData)
	}
}
