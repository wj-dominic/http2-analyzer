package tls

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"hash"
	"io"

	"golang.org/x/crypto/hkdf"
)

// Common errors
var (
	// ErrKeyNotFound is returned when no key is found for the given client random
	ErrKeyNotFound = errors.New("key not found for client random")

	// ErrInvalidKeylog is returned when the keylog file is invalid or empty
	ErrInvalidKeylog = errors.New("invalid or empty keylog file")

	// ErrDecryptionFailed is returned when decryption fails
	ErrDecryptionFailed = errors.New("decryption failed")

	// ErrInvalidNonce is returned when the nonce size is invalid
	ErrInvalidNonce = errors.New("invalid nonce size")
)

// Decryptor handles TLS 1.3 decryption using SSL keylog data.
type Decryptor struct {
	entries []KeylogEntry
	// Map of client random (hex string) -> secret
	keys map[string][]byte
}

// NewDecryptor creates a new Decryptor by loading keys from an SSL keylog file.
// The keylog file should be in NSS Key Log format (same as Chrome/Firefox).
//
// Returns an error if the file cannot be read or parsed.
func NewDecryptor(keylogPath string) (*Decryptor, error) {
	entries, err := ParseKeylog(keylogPath)
	if err != nil {
		return nil, fmt.Errorf("parsing keylog: %w", err)
	}

	if len(entries) == 0 {
		return nil, ErrInvalidKeylog
	}

	d := &Decryptor{
		entries: entries,
		keys:    make(map[string][]byte),
	}

	// Build key lookup map
	for _, entry := range entries {
		// Use hex encoding of client random as key
		key := fmt.Sprintf("%x", entry.ClientRandom)
		d.keys[key] = entry.Secret
	}

	return d, nil
}

// GetSecret retrieves the secret for a given client random value.
// Returns ErrKeyNotFound if no matching key exists.
func (d *Decryptor) GetSecret(clientRandom []byte) ([]byte, error) {
	key := fmt.Sprintf("%x", clientRandom)
	secret, ok := d.keys[key]
	if !ok {
		return nil, ErrKeyNotFound
	}
	return secret, nil
}

// GetSecretByLabel retrieves the secret for a given client random and label.
// This is useful for getting specific secrets like CLIENT_TRAFFIC_SECRET_0.
func (d *Decryptor) GetSecretByLabel(clientRandom []byte, label string) ([]byte, error) {
	clientRandomHex := fmt.Sprintf("%x", clientRandom)
	
	// Search for a matching entry with the specific label
	for _, entry := range d.entries {
		entryRandomHex := fmt.Sprintf("%x", entry.ClientRandom)
		if entryRandomHex == clientRandomHex && entry.Label == label {
			return entry.Secret, nil
		}
	}
	
	return nil, fmt.Errorf("key not found for client random with label %s", label)
}

// KeyCount returns the number of keys loaded from the keylog file.
func (d *Decryptor) KeyCount() int {
	return len(d.keys)
}

// HasKey checks if a key exists for the given client random.
func (d *Decryptor) HasKey(clientRandom []byte) bool {
	key := fmt.Sprintf("%x", clientRandom)
	_, ok := d.keys[key]
	return ok
}

// hkdfExpandLabel implements HKDF-Expand-Label from RFC 8446 Section 7.1.
//
// HKDF-Expand-Label(Secret, Label, Context, Length) =
//     HKDF-Expand(Secret, HkdfLabel, Length)
//
// Where HkdfLabel is specified as:
//
//	struct {
//	    uint16 length = Length;
//	    opaque label<7..255> = "tls13 " + Label;
//	    opaque context<0..255> = Context;
//	} HkdfLabel;
func hkdfExpandLabel(hash func() hash.Hash, secret []byte, label string, context []byte, length int) ([]byte, error) {
	// Construct HkdfLabel structure
	hkdfLabel := make([]byte, 0, 2+1+6+len(label)+1+len(context))

	// uint16 length
	hkdfLabel = append(hkdfLabel, byte(length>>8), byte(length))

	// opaque label<7..255> = "tls13 " + Label
	fullLabel := "tls13 " + label
	hkdfLabel = append(hkdfLabel, byte(len(fullLabel)))
	hkdfLabel = append(hkdfLabel, []byte(fullLabel)...)

	// opaque context<0..255>
	hkdfLabel = append(hkdfLabel, byte(len(context)))
	hkdfLabel = append(hkdfLabel, context...)

	// HKDF-Expand
	out := make([]byte, length)
	r := hkdf.Expand(hash, secret, hkdfLabel)
	if _, err := io.ReadFull(r, out); err != nil {
		return nil, fmt.Errorf("hkdf expand: %w", err)
	}

	return out, nil
}

// DeriveSecret implements Derive-Secret from RFC 8446 Section 7.1.
//
// Derive-Secret(Secret, Label, Messages) =
//     HKDF-Expand-Label(Secret, Label, Transcript-Hash(Messages), Hash.length)
func deriveSecret(hash func() hash.Hash, secret []byte, label string, transcript []byte) ([]byte, error) {
	// Compute transcript hash
	h := hash()
	transcriptHash := h.Sum(transcript)

	// Get hash length
	hashLen := h.Size()

	return hkdfExpandLabel(hash, secret, label, transcriptHash, hashLen)
}

// DeriveTrafficKeys derives the traffic encryption keys from a traffic secret using HKDF-Expand-Label.
// This implements the TLS 1.3 key derivation as specified in RFC 8446 Section 7.3.
//
// Parameters:
//   - secret: The traffic secret (e.g., client_application_traffic_secret_0)
//   - keyLen: Length of the key to derive (16 for AES-128-GCM, 32 for AES-256-GCM)
//
// Returns the derived key and IV.
func DeriveTrafficKeys(secret []byte, keyLen int) (key, iv []byte, err error) {
	hash := sha256.New

	// Derive write key
	key, err = hkdfExpandLabel(hash, secret, "key", nil, keyLen)
	if err != nil {
		return nil, nil, fmt.Errorf("deriving key: %w", err)
	}

	// Derive write IV (always 12 bytes for TLS 1.3)
	iv, err = hkdfExpandLabel(hash, secret, "iv", nil, 12)
	if err != nil {
		return nil, nil, fmt.Errorf("deriving IV: %w", err)
	}

	return key, iv, nil
}

// DecryptAESGCM decrypts TLS 1.3 application data using AES-GCM.
//
// Parameters:
//   - key: The encryption key (16 or 32 bytes for AES-128-GCM or AES-256-GCM)
//   - nonce: The nonce/IV for this record (12 bytes)
//   - ciphertext: The encrypted data including authentication tag
//   - additionalData: Additional authenticated data (TLS record header)
//
// Returns the decrypted plaintext or an error.
func DecryptAESGCM(key, nonce, ciphertext, additionalData []byte) ([]byte, error) {
	if len(nonce) != 12 {
		return nil, ErrInvalidNonce
	}

	// Create AES cipher
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("creating cipher: %w", err)
	}

	// Create GCM mode
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("creating GCM: %w", err)
	}

	// Decrypt
	plaintext, err := gcm.Open(nil, nonce, ciphertext, additionalData)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecryptionFailed, err)
	}

	return plaintext, nil
}

// ComputeNonce computes the per-record nonce for TLS 1.3.
// The nonce is computed as: per_record_nonce = write_iv XOR seq_num
// where seq_num is the 64-bit sequence number, left-padded with zeros.
func ComputeNonce(writeIV []byte, seqNum uint64) []byte {
	nonce := make([]byte, 12)
	copy(nonce, writeIV)

	// XOR with sequence number (big-endian, right-aligned)
	seqBytes := make([]byte, 8)
	binary.BigEndian.PutUint64(seqBytes, seqNum)

	for i := 0; i < 8; i++ {
		nonce[4+i] ^= seqBytes[i]
	}

	return nonce
}

// DecryptRecord decrypts a TLS 1.3 application data record.
// This is a high-level function that combines key derivation and decryption.
//
// Parameters:
//   - clientRandom: The client random from the TLS handshake
//   - seqNum: The sequence number of this record (starts at 0)
//   - ciphertext: The encrypted record data (including auth tag)
//   - additionalData: The TLS record header (5 bytes: type, version, length)
//   - keyLen: Key length (16 for AES-128-GCM, 32 for AES-256-GCM)
//
// Returns the decrypted application data or an error.
func (d *Decryptor) DecryptRecord(clientRandom []byte, seqNum uint64, ciphertext, additionalData []byte, keyLen int) ([]byte, error) {
	// Get the traffic secret
	secret, err := d.GetSecret(clientRandom)
	if err != nil {
		return nil, err
	}

	// Derive traffic keys using RFC 8446 compliant key derivation
	key, writeIV, err := DeriveTrafficKeys(secret, keyLen)
	if err != nil {
		return nil, err
	}

	// Compute per-record nonce
	nonce := ComputeNonce(writeIV, seqNum)

	// Decrypt
	return DecryptAESGCM(key, nonce, ciphertext, additionalData)
}
