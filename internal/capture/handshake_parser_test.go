package capture

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestParseHandshakeMessage_ClientHello(t *testing.T) {
	// Create a synthetic ClientHello handshake message
	// Type: 0x01 (ClientHello)
	// Length: 0x000034 (52 bytes)
	// Data: 52 bytes of ClientHello data
	
	data := make([]byte, 4+52) // 4 bytes header + 52 bytes data
	data[0] = HandshakeTypeClientHello
	data[1] = 0x00
	data[2] = 0x00
	data[3] = 0x34 // Length = 52
	
	// Fill with some data (version + 32-byte random + empty session id + etc)
	copy(data[4:], make([]byte, 52))
	
	msg, err := ParseHandshakeMessage(data)
	if err != nil {
		t.Fatalf("ParseHandshakeMessage failed: %v", err)
	}
	
	if msg.Type != HandshakeTypeClientHello {
		t.Errorf("Expected type %d, got %d", HandshakeTypeClientHello, msg.Type)
	}
	
	if msg.Length != 52 {
		t.Errorf("Expected length 52, got %d", msg.Length)
	}
	
	if len(msg.Data) != 52 {
		t.Errorf("Expected data length 52, got %d", len(msg.Data))
	}
}

func TestParseHandshakeMessage_Incomplete(t *testing.T) {
	// Only 3 bytes (missing data)
	data := []byte{0x01, 0x00, 0x10}
	
	_, err := ParseHandshakeMessage(data)
	if err == nil {
		t.Error("Expected error for incomplete handshake message, got nil")
	}
}

func TestParseHandshakeMessage_TruncatedData(t *testing.T) {
	// Header says 100 bytes, but only 10 bytes of data
	data := []byte{
		0x01,       // Type: ClientHello
		0x00, 0x00, 0x64, // Length: 100 bytes
		// Only 10 bytes of data
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09,
	}
	
	_, err := ParseHandshakeMessage(data)
	if err == nil {
		t.Error("Expected error for truncated handshake data, got nil")
	}
}

func TestParseClientHello(t *testing.T) {
	// Create a minimal ClientHello
	data := make([]byte, 0)
	buf := bytes.NewBuffer(data)
	
	// Version (2 bytes) - TLS 1.2
	buf.Write([]byte{0x03, 0x03})
	
	// Random (32 bytes)
	random := make([]byte, 32)
	for i := range random {
		random[i] = byte(i)
	}
	buf.Write(random)
	
	// SessionID Length (1 byte) - empty
	buf.WriteByte(0x00)
	
	// CipherSuites Length (2 bytes) - 4 bytes (2 cipher suites)
	buf.Write([]byte{0x00, 0x04})
	
	// CipherSuites (2 cipher suites)
	buf.Write([]byte{0x13, 0x01}) // TLS_AES_128_GCM_SHA256
	buf.Write([]byte{0x13, 0x02}) // TLS_AES_256_GCM_SHA384
	
	// CompressionMethods Length (1 byte) - 1 byte
	buf.WriteByte(0x01)
	
	// CompressionMethods (1 byte) - null compression
	buf.WriteByte(0x00)
	
	hello, err := ParseClientHello(buf.Bytes())
	if err != nil {
		t.Fatalf("ParseClientHello failed: %v", err)
	}
	
	if hello.Version != 0x0303 {
		t.Errorf("Expected version 0x0303, got 0x%04x", hello.Version)
	}
	
	// Check random
	for i := 0; i < 32; i++ {
		if hello.Random[i] != byte(i) {
			t.Errorf("Random[%d]: expected %d, got %d", i, i, hello.Random[i])
		}
	}
	
	if len(hello.SessionID) != 0 {
		t.Errorf("Expected empty session ID, got %d bytes", len(hello.SessionID))
	}
	
	if len(hello.CipherSuites) != 2 {
		t.Fatalf("Expected 2 cipher suites, got %d", len(hello.CipherSuites))
	}
	
	if hello.CipherSuites[0] != 0x1301 {
		t.Errorf("CipherSuite[0]: expected 0x1301, got 0x%04x", hello.CipherSuites[0])
	}
	
	if hello.CipherSuites[1] != 0x1302 {
		t.Errorf("CipherSuite[1]: expected 0x1302, got 0x%04x", hello.CipherSuites[1])
	}
	
	if len(hello.CompressionMethods) != 1 {
		t.Errorf("Expected 1 compression method, got %d", len(hello.CompressionMethods))
	}
	
	if hello.CompressionMethods[0] != 0x00 {
		t.Errorf("CompressionMethod[0]: expected 0x00, got 0x%02x", hello.CompressionMethods[0])
	}
	
	t.Logf("Parsed ClientHello successfully")
	t.Logf("  Version: 0x%04x", hello.Version)
	t.Logf("  Random: %s", hex.EncodeToString(hello.Random[:]))
	t.Logf("  CipherSuites: %d", len(hello.CipherSuites))
}

func TestParseClientHello_TooShort(t *testing.T) {
	// Only 30 bytes (need at least 34)
	data := make([]byte, 30)
	
	_, err := ParseClientHello(data)
	if err == nil {
		t.Error("Expected error for too short ClientHello, got nil")
	}
}

func TestExtractClientRandom(t *testing.T) {
	// Create a complete handshake message with ClientHello
	
	// Build ClientHello data
	clientHelloData := make([]byte, 0)
	buf := bytes.NewBuffer(clientHelloData)
	
	// Version
	buf.Write([]byte{0x03, 0x03})
	
	// Random
	expectedRandom := [32]byte{}
	for i := 0; i < 32; i++ {
		expectedRandom[i] = byte(0xAA + i)
	}
	buf.Write(expectedRandom[:])
	
	// SessionID (empty)
	buf.WriteByte(0x00)
	
	// CipherSuites (2 bytes length + 2 bytes data)
	buf.Write([]byte{0x00, 0x02, 0x13, 0x01})
	
	// CompressionMethods (1 byte length + 1 byte data)
	buf.Write([]byte{0x01, 0x00})
	
	// Build handshake message
	handshakeData := make([]byte, 4+buf.Len())
	handshakeData[0] = HandshakeTypeClientHello
	length := buf.Len()
	handshakeData[1] = byte(length >> 16)
	handshakeData[2] = byte(length >> 8)
	handshakeData[3] = byte(length)
	copy(handshakeData[4:], buf.Bytes())
	
	// Extract Client Random
	random, err := ExtractClientRandom(handshakeData)
	if err != nil {
		t.Fatalf("ExtractClientRandom failed: %v", err)
	}
	
	if random != expectedRandom {
		t.Errorf("Random mismatch")
		t.Errorf("  Expected: %s", hex.EncodeToString(expectedRandom[:]))
		t.Errorf("  Got:      %s", hex.EncodeToString(random[:]))
	}
	
	t.Logf("✅ Extracted Client Random: %s", hex.EncodeToString(random[:]))
}

func TestExtractClientRandom_NotClientHello(t *testing.T) {
	// Create ServerHello instead
	data := make([]byte, 40)
	data[0] = HandshakeTypeServerHello // 0x02
	data[1] = 0x00
	data[2] = 0x00
	data[3] = 0x24 // Length
	
	_, err := ExtractClientRandom(data)
	if err == nil {
		t.Error("Expected error for non-ClientHello, got nil")
	}
}

func TestHandshakeTypes(t *testing.T) {
	types := map[string]uint8{
		"ClientHello":          HandshakeTypeClientHello,
		"ServerHello":          HandshakeTypeServerHello,
		"NewSessionTicket":     HandshakeTypeNewSessionTicket,
		"EncryptedExtensions":  HandshakeTypeEncryptedExtensions,
		"Certificate":          HandshakeTypeCertificate,
		"CertificateRequest":   HandshakeTypeCertificateRequest,
		"CertificateVerify":    HandshakeTypeCertificateVerify,
		"Finished":             HandshakeTypeFinished,
	}
	
	for name, value := range types {
		t.Logf("%s: 0x%02x", name, value)
	}
}
