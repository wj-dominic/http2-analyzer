// Package tls provides TLS 1.3 decryption capabilities using SSL keylog files.
//
// The package supports parsing SSL keylog files (NSS Key Log format) and
// performing basic TLS 1.3 application data decryption.
package tls

import (
	"bufio"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

// KeylogEntry represents a single entry from an SSL keylog file.
// The keylog file follows the NSS Key Log format used by browsers and tools.
type KeylogEntry struct {
	Label        string // Label type (e.g., CLIENT_RANDOM, CLIENT_HANDSHAKE_TRAFFIC_SECRET)
	ClientRandom []byte // Client random value (32 bytes)
	Secret       []byte // Secret key material
}

// ParseKeylog reads and parses an SSL keylog file.
// The file should be in NSS Key Log format, with each line containing:
// <Label> <ClientRandom-hex> <Secret-hex>
//
// Lines starting with '#' are treated as comments and ignored.
// Empty lines are also ignored.
//
// Example keylog entry:
//   CLIENT_RANDOM 5b3...f2a 3d8...91c
//
// Returns a slice of KeylogEntry or an error if the file cannot be read.
func ParseKeylog(path string) ([]KeylogEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("opening keylog file: %w", err)
	}
	defer f.Close()

	var entries []KeylogEntry
	scanner := bufio.NewScanner(f)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := strings.TrimSpace(scanner.Text())

		// Skip empty lines and comments
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// Parse line: <Label> <ClientRandom> <Secret>
		parts := strings.Fields(line)
		if len(parts) < 3 {
			// Skip malformed lines (lenient parsing)
			continue
		}

		label := parts[0]
		clientRandomHex := parts[1]
		secretHex := parts[2]

		// Decode hex strings
		clientRandom, err := hex.DecodeString(clientRandomHex)
		if err != nil {
			// Skip lines with invalid hex
			continue
		}

		secret, err := hex.DecodeString(secretHex)
		if err != nil {
			// Skip lines with invalid hex
			continue
		}

		entries = append(entries, KeylogEntry{
			Label:        label,
			ClientRandom: clientRandom,
			Secret:       secret,
		})
	}

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("reading keylog file: %w", err)
	}

	return entries, nil
}
