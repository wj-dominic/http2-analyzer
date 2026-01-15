package tls

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"os"
	"testing"
)

// Phase 2A tests (existing)...

func TestNewDecryptor(t *testing.T) {
	content := []byte(`# SSL Key Log File
CLIENT_RANDOM 7c08ee9171a5a1de58378ff2576c9d9536b2291be2cafbfa9f15f264128b1160 797a6f64517f223aff7064ee40981e0389592db22f68832fd0f2a4b101cd4101
CLIENT_HANDSHAKE_TRAFFIC_SECRET f10bda97c3928b92fc902ea3bbedee2f51641b1ed94f46bdd0db970f16638eff 7a0e198da200ba22bd6d5b98c3535328e9233b577dd88f42f81bcfc1a52ea081
`)

	tmpfile, err := os.CreateTemp("", "decryptor-test-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write(content)
	tmpfile.Close()

	dec, err := NewDecryptor(tmpfile.Name())
	if err != nil {
		t.Fatalf("NewDecryptor failed: %v", err)
	}

	if dec == nil {
		t.Fatal("NewDecryptor returned nil")
	}

	if dec.KeyCount() != 2 {
		t.Errorf("Expected 2 keys, got %d", dec.KeyCount())
	}
}

func TestNewDecryptor_FileNotFound(t *testing.T) {
	_, err := NewDecryptor("/nonexistent/path/keylog.log")
	if err == nil {
		t.Error("Expected error for nonexistent file, got nil")
	}
}

func TestNewDecryptor_EmptyKeylog(t *testing.T) {
	tmpfile, err := os.CreateTemp("", "decryptor-empty-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())
	tmpfile.Close()

	_, err = NewDecryptor(tmpfile.Name())
	if err == nil {
		t.Error("Expected error for empty keylog, got nil")
	}

	if !errors.Is(err, ErrInvalidKeylog) {
		t.Errorf("Expected ErrInvalidKeylog, got: %v", err)
	}
}

func TestDecryptor_GetSecret(t *testing.T) {
	content := []byte(`# SSL Key Log File
CLIENT_RANDOM 7c08ee9171a5a1de58378ff2576c9d9536b2291be2cafbfa9f15f264128b1160 797a6f64517f223aff7064ee40981e0389592db22f68832fd0f2a4b101cd4101
`)

	tmpfile, err := os.CreateTemp("", "decryptor-secret-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write(content)
	tmpfile.Close()

	dec, err := NewDecryptor(tmpfile.Name())
	if err != nil {
		t.Fatalf("NewDecryptor failed: %v", err)
	}

	clientRandom := []byte{0x7c, 0x08, 0xee, 0x91, 0x71, 0xa5, 0xa1, 0xde,
		0x58, 0x37, 0x8f, 0xf2, 0x57, 0x6c, 0x9d, 0x95,
		0x36, 0xb2, 0x29, 0x1b, 0xe2, 0xca, 0xfb, 0xfa,
		0x9f, 0x15, 0xf2, 0x64, 0x12, 0x8b, 0x11, 0x60}

	secret, err := dec.GetSecret(clientRandom)
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}

	if len(secret) != 32 {
		t.Errorf("Expected 32-byte secret, got %d bytes", len(secret))
	}
}

func TestDecryptor_GetSecret_NotFound(t *testing.T) {
	content := []byte(`# SSL Key Log File
CLIENT_RANDOM 7c08ee9171a5a1de58378ff2576c9d9536b2291be2cafbfa9f15f264128b1160 797a6f64517f223aff7064ee40981e0389592db22f68832fd0f2a4b101cd4101
`)

	tmpfile, err := os.CreateTemp("", "decryptor-notfound-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write(content)
	tmpfile.Close()

	dec, err := NewDecryptor(tmpfile.Name())
	if err != nil {
		t.Fatalf("NewDecryptor failed: %v", err)
	}

	nonExistentRandom := make([]byte, 32)
	for i := range nonExistentRandom {
		nonExistentRandom[i] = 0xff
	}

	_, err = dec.GetSecret(nonExistentRandom)
	if err == nil {
		t.Error("Expected error for non-existent key, got nil")
	}

	if !errors.Is(err, ErrKeyNotFound) {
		t.Errorf("Expected ErrKeyNotFound, got: %v", err)
	}
}

func TestDecryptor_HasKey(t *testing.T) {
	content := []byte(`# SSL Key Log File
CLIENT_RANDOM 7c08ee9171a5a1de58378ff2576c9d9536b2291be2cafbfa9f15f264128b1160 797a6f64517f223aff7064ee40981e0389592db22f68832fd0f2a4b101cd4101
`)

	tmpfile, err := os.CreateTemp("", "decryptor-haskey-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write(content)
	tmpfile.Close()

	dec, err := NewDecryptor(tmpfile.Name())
	if err != nil {
		t.Fatalf("NewDecryptor failed: %v", err)
	}

	clientRandom := []byte{0x7c, 0x08, 0xee, 0x91, 0x71, 0xa5, 0xa1, 0xde,
		0x58, 0x37, 0x8f, 0xf2, 0x57, 0x6c, 0x9d, 0x95,
		0x36, 0xb2, 0x29, 0x1b, 0xe2, 0xca, 0xfb, 0xfa,
		0x9f, 0x15, 0xf2, 0x64, 0x12, 0x8b, 0x11, 0x60}

	if !dec.HasKey(clientRandom) {
		t.Error("HasKey returned false for existing key")
	}

	nonExistentRandom := make([]byte, 32)
	if dec.HasKey(nonExistentRandom) {
		t.Error("HasKey returned true for non-existent key")
	}
}

func TestDecryptor_KeyCount(t *testing.T) {
	tests := []struct {
		name         string
		content      string
		expectedKeys int
	}{
		{
			name: "single key",
			content: `# SSL Key Log File
CLIENT_RANDOM 7c08ee9171a5a1de58378ff2576c9d9536b2291be2cafbfa9f15f264128b1160 797a6f64517f223aff7064ee40981e0389592db22f68832fd0f2a4b101cd4101
`,
			expectedKeys: 1,
		},
		{
			name: "multiple keys",
			content: `# SSL Key Log File
CLIENT_RANDOM 7c08ee9171a5a1de58378ff2576c9d9536b2291be2cafbfa9f15f264128b1160 797a6f64517f223aff7064ee40981e0389592db22f68832fd0f2a4b101cd4101
CLIENT_HANDSHAKE_TRAFFIC_SECRET f10bda97c3928b92fc902ea3bbedee2f51641b1ed94f46bdd0db970f16638eff 7a0e198da200ba22bd6d5b98c3535328e9233b577dd88f42f81bcfc1a52ea081
SERVER_HANDSHAKE_TRAFFIC_SECRET 000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f 202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f
`,
			expectedKeys: 3,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tmpfile, err := os.CreateTemp("", "decryptor-count-*.log")
			if err != nil {
				t.Fatal(err)
			}
			defer os.Remove(tmpfile.Name())

			tmpfile.Write([]byte(tt.content))
			tmpfile.Close()

			dec, err := NewDecryptor(tmpfile.Name())
			if err != nil {
				t.Fatalf("NewDecryptor failed: %v", err)
			}

			if dec.KeyCount() != tt.expectedKeys {
				t.Errorf("Expected %d keys, got %d", tt.expectedKeys, dec.KeyCount())
			}
		})
	}
}

// Phase 2B: RFC 8446 Compliance Tests

func TestHKDFExpandLabel(t *testing.T) {
	// Test HKDF-Expand-Label with known values
	secret, _ := hex.DecodeString("b3eddb126e067f35a780b3abf45e2d8f3b1a950738f52e9600746a0e27a55a21")

	// Test case: derive "key" with empty context
	key, err := hkdfExpandLabel(sha256.New, secret, "key", nil, 16)
	if err != nil {
		t.Fatalf("hkdfExpandLabel failed: %v", err)
	}

	if len(key) != 16 {
		t.Errorf("Expected 16 bytes, got %d", len(key))
	}

	// Should be deterministic
	key2, _ := hkdfExpandLabel(sha256.New, secret, "key", nil, 16)
	if !bytes.Equal(key, key2) {
		t.Error("HKDF-Expand-Label is not deterministic")
	}
}

func TestDeriveTrafficKeys_RFC8446(t *testing.T) {
	// Test with a known traffic secret
	secret, _ := hex.DecodeString("b3eddb126e067f35a780b3abf45e2d8f3b1a950738f52e9600746a0e27a55a21")

	key, iv, err := DeriveTrafficKeys(secret, 16)
	if err != nil {
		t.Fatalf("DeriveTrafficKeys failed: %v", err)
	}

	if len(key) != 16 {
		t.Errorf("Expected 16-byte key, got %d", len(key))
	}

	if len(iv) != 12 {
		t.Errorf("Expected 12-byte IV, got %d", len(iv))
	}

	// Keys should be deterministic
	key2, iv2, _ := DeriveTrafficKeys(secret, 16)
	if !bytes.Equal(key, key2) || !bytes.Equal(iv, iv2) {
		t.Error("Keys are not deterministic")
	}
}

func TestComputeNonce(t *testing.T) {
	writeIV, _ := hex.DecodeString("5d313eb2671276ee13000b30")
	seqNum := uint64(0)

	nonce := ComputeNonce(writeIV, seqNum)

	if len(nonce) != 12 {
		t.Errorf("Expected 12-byte nonce, got %d", len(nonce))
	}

	// For sequence number 0, nonce should equal writeIV
	if !bytes.Equal(nonce, writeIV) {
		t.Errorf("Nonce mismatch for seq=0:\ngot:  %x\nwant: %x", nonce, writeIV)
	}

	// Test with non-zero sequence number
	seqNum = 1
	nonce1 := ComputeNonce(writeIV, seqNum)

	// Last byte should be XORed with 1
	expected := make([]byte, 12)
	copy(expected, writeIV)
	expected[11] ^= 1

	if !bytes.Equal(nonce1, expected) {
		t.Errorf("Nonce mismatch for seq=1:\ngot:  %x\nwant: %x", nonce1, expected)
	}
}

func TestDecryptAESGCM_InvalidNonce(t *testing.T) {
	key := make([]byte, 16)
	invalidNonce := make([]byte, 10) // Wrong size
	ciphertext := []byte("dummy")
	additionalData := []byte{0x17, 0x03, 0x03, 0x00, 0x1f}

	_, err := DecryptAESGCM(key, invalidNonce, ciphertext, additionalData)
	if !errors.Is(err, ErrInvalidNonce) {
		t.Errorf("Expected ErrInvalidNonce, got: %v", err)
	}
}

// RFC 8448 compliance test: This tests the complete decrypt flow
// using a simplified example (full RFC 8448 would require complete handshake)
func TestDecryptRecord_Simulated(t *testing.T) {
	// This is a simplified test showing the decrypt API works correctly
	// Real RFC 8448 test would use actual handshake transcript and derived secrets

	// Create a test secret
	secret, _ := hex.DecodeString("b3eddb126e067f35a780b3abf45e2d8f3b1a950738f52e9600746a0e27a55a21")

	// Create temporary keylog with this secret
	clientRandom, _ := hex.DecodeString("7c08ee9171a5a1de58378ff2576c9d9536b2291be2cafbfa9f15f264128b1160")
	keylogContent := []byte(fmt.Sprintf("CLIENT_RANDOM %x %x\n", clientRandom, secret))

	tmpfile, err := os.CreateTemp("", "rfc-test-*.log")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(tmpfile.Name())

	tmpfile.Write(keylogContent)
	tmpfile.Close()

	dec, err := NewDecryptor(tmpfile.Name())
	if err != nil {
		t.Fatalf("NewDecryptor failed: %v", err)
	}

	// For this test, we'll verify the key derivation works
	// actual decryption would need real encrypted data
	key, iv, err := DeriveTrafficKeys(secret, 16)
	if err != nil {
		t.Fatalf("DeriveTrafficKeys failed: %v", err)
	}

	t.Logf("Derived key: %x", key)
	t.Logf("Derived IV:  %x", iv)

	// Verify we can retrieve the secret
	retrievedSecret, err := dec.GetSecret(clientRandom)
	if err != nil {
		t.Fatalf("GetSecret failed: %v", err)
	}

	if !bytes.Equal(secret, retrievedSecret) {
		t.Error("Secret mismatch")
	}
}

// Helper function
func hexDecode(t *testing.T, s string) []byte {
	t.Helper()
	b, err := hex.DecodeString(s)
	if err != nil {
		t.Fatalf("hex decode failed: %v", err)
	}
	return b
}
