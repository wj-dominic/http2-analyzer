// Package export provides functionality for saving and loading HTTP/2 capture data.
package export

import (
	"os"

	jsoniter "github.com/json-iterator/go"
	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// json is a jsoniter instance configured for compatibility with standard library.
// We use jsoniter for better performance compared to encoding/json.
var json = jsoniter.ConfigCompatibleWithStandardLibrary

// SaveJSON saves a Capture to a JSON file with pretty-printed formatting.
// The file will be created if it doesn't exist, or overwritten if it does.
//
// Parameters:
//   - capture: The Capture structure to save
//   - path: The file path where JSON will be written
//
// Returns:
//   - error: nil on success, or an error if file creation or encoding fails
//
// Example:
//
//	capture := model.NewCapture()
//	err := SaveJSON(capture, "output.json")
//	if err != nil {
//	    log.Fatal(err)
//	}
func SaveJSON(capture *model.Capture, path string) error {
	// Create the file
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	// Create encoder with pretty-print indentation
	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")

	// Encode the capture structure
	return encoder.Encode(capture)
}

// LoadJSON loads a Capture from a JSON file.
//
// Parameters:
//   - path: The file path to read JSON from
//
// Returns:
//   - *model.Capture: The loaded Capture structure
//   - error: nil on success, or an error if file opening or decoding fails
//
// Example:
//
//	capture, err := LoadJSON("input.json")
//	if err != nil {
//	    log.Fatal(err)
//	}
//	fmt.Printf("Loaded %d streams\n", len(capture.Streams))
func LoadJSON(path string) (*model.Capture, error) {
	// Open the file
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Create decoder
	decoder := json.NewDecoder(file)

	// Decode into Capture structure
	var capture model.Capture
	if err := decoder.Decode(&capture); err != nil {
		return nil, err
	}

	return &capture, nil
}
