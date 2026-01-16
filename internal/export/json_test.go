package export

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

// TestSaveJSON tests the SaveJSON function.
func TestSaveJSON(t *testing.T) {
	// Create a sample capture
	capture := model.NewCapture()
	capture.Metadata = model.CaptureMetadata{
		SourceFile:   "test.pcap",
		Filter:       "tcp.port == 443",
		CaptureTime:  time.Now(),
		AnalyzedTime: time.Now(),
		TotalPackets: 100,
		TotalStreams: 2,
		TotalFrames:  10,
	}

	// Add a stream
	stream := model.NewStream(1)
	stream.Method = "GET"
	stream.Path = "/api/test"
	stream.Status = "200"
	capture.Streams[1] = stream

	// Create temporary file
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "test_capture.json")

	// Save JSON
	err := SaveJSON(capture, path)
	if err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(path); os.IsNotExist(err) {
		t.Fatalf("JSON file was not created: %s", path)
	}

	// Verify file content is valid JSON by reading it
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("Failed to read saved file: %v", err)
	}

	if len(data) == 0 {
		t.Fatal("Saved JSON file is empty")
	}

	// Verify JSON structure contains expected fields
	content := string(data)
	if !contains(content, "test.pcap") {
		t.Error("JSON does not contain expected SourceFile")
	}
	if !contains(content, "tcp.port == 443") {
		t.Error("JSON does not contain expected Filter")
	}
}

// TestLoadJSON tests the LoadJSON function.
func TestLoadJSON(t *testing.T) {
	// Create a test capture and save it
	capture := model.NewCapture()
	capture.Metadata = model.CaptureMetadata{
		SourceFile:   "load_test.pcap",
		TotalStreams: 1,
	}

	stream := model.NewStream(3)
	stream.Method = "POST"
	stream.Path = "/api/data"
	capture.Streams[3] = stream

	// Save to temporary file
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "load_test.json")
	if err := SaveJSON(capture, path); err != nil {
		t.Fatalf("Failed to save test file: %v", err)
	}

	// Load the JSON
	loaded, err := LoadJSON(path)
	if err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}

	// Verify loaded data
	if loaded.Metadata.SourceFile != "load_test.pcap" {
		t.Errorf("Expected SourceFile 'load_test.pcap', got '%s'", loaded.Metadata.SourceFile)
	}

	if len(loaded.Streams) != 1 {
		t.Errorf("Expected 1 stream, got %d", len(loaded.Streams))
	}

	if stream, ok := loaded.Streams[3]; ok {
		if stream.Method != "POST" {
			t.Errorf("Expected Method 'POST', got '%s'", stream.Method)
		}
		if stream.Path != "/api/data" {
			t.Errorf("Expected Path '/api/data', got '%s'", stream.Path)
		}
	} else {
		t.Error("Stream ID 3 not found in loaded data")
	}
}

// TestSaveLoadRoundTrip tests saving and loading a complete capture.
func TestSaveLoadRoundTrip(t *testing.T) {
	// Create a comprehensive capture structure
	original := model.NewCapture()
	original.Metadata = model.CaptureMetadata{
		SourceFile:   "roundtrip.pcap",
		Filter:       "http2",
		CaptureTime:  time.Date(2024, 1, 15, 10, 30, 0, 0, time.UTC),
		AnalyzedTime: time.Date(2024, 1, 15, 11, 0, 0, 0, time.UTC),
		TotalPackets: 500,
		TotalStreams: 3,
		TotalFrames:  25,
	}

	// Add multiple streams with frames
	for i := 1; i <= 3; i++ {
		stream := model.NewStream(i)
		stream.Method = "GET"
		stream.Path = "/stream/" + string(rune('0'+i))
		stream.Status = "200"
		stream.TotalBytes = int64(1024 * i)
		stream.IsComplete = true

		// Add frames to stream
		for j := 0; j < 5; j++ {
			frame := &model.Frame{
				GlobalIndex: i*10 + j,
				StreamIndex: j,
				Type:        "DATA",
				StreamID:    i,
				Flags:       map[string]bool{"END_STREAM": j == 4},
				Length:      100,
				Timestamp:   time.Now(),
				SrcIP:       "192.168.1.1",
				DstIP:       "192.168.1.2",
				SrcPort:     12345,
				DstPort:     443,
			}
			if j == 0 {
				frame.Type = "HEADERS"
				frame.Headers = map[string]string{
					":method": "GET",
					":path":   stream.Path,
				}
			}
			stream.AddFrame(frame)
		}

		original.Streams[i] = stream
	}

	// Save to file
	tmpDir := t.TempDir()
	path := filepath.Join(tmpDir, "roundtrip.json")
	if err := SaveJSON(original, path); err != nil {
		t.Fatalf("SaveJSON failed: %v", err)
	}

	// Load from file
	loaded, err := LoadJSON(path)
	if err != nil {
		t.Fatalf("LoadJSON failed: %v", err)
	}

	// Compare metadata
	if loaded.Metadata.SourceFile != original.Metadata.SourceFile {
		t.Errorf("SourceFile mismatch: expected '%s', got '%s'",
			original.Metadata.SourceFile, loaded.Metadata.SourceFile)
	}
	if loaded.Metadata.Filter != original.Metadata.Filter {
		t.Errorf("Filter mismatch: expected '%s', got '%s'",
			original.Metadata.Filter, loaded.Metadata.Filter)
	}
	if loaded.Metadata.TotalStreams != original.Metadata.TotalStreams {
		t.Errorf("TotalStreams mismatch: expected %d, got %d",
			original.Metadata.TotalStreams, loaded.Metadata.TotalStreams)
	}

	// Compare streams
	if len(loaded.Streams) != len(original.Streams) {
		t.Fatalf("Stream count mismatch: expected %d, got %d",
			len(original.Streams), len(loaded.Streams))
	}

	for id, origStream := range original.Streams {
		loadedStream, ok := loaded.Streams[id]
		if !ok {
			t.Errorf("Stream ID %d missing in loaded data", id)
			continue
		}

		if loadedStream.Method != origStream.Method {
			t.Errorf("Stream %d: Method mismatch: expected '%s', got '%s'",
				id, origStream.Method, loadedStream.Method)
		}
		if loadedStream.Path != origStream.Path {
			t.Errorf("Stream %d: Path mismatch: expected '%s', got '%s'",
				id, origStream.Path, loadedStream.Path)
		}
		if len(loadedStream.Frames) != len(origStream.Frames) {
			t.Errorf("Stream %d: Frame count mismatch: expected %d, got %d",
				id, len(origStream.Frames), len(loadedStream.Frames))
		}

		// Compare frames
		for i, origFrame := range origStream.Frames {
			if i >= len(loadedStream.Frames) {
				break
			}
			loadedFrame := loadedStream.Frames[i]

			if loadedFrame.Type != origFrame.Type {
				t.Errorf("Stream %d, Frame %d: Type mismatch: expected '%s', got '%s'",
					id, i, origFrame.Type, loadedFrame.Type)
			}
			if loadedFrame.StreamID != origFrame.StreamID {
				t.Errorf("Stream %d, Frame %d: StreamID mismatch: expected %d, got %d",
					id, i, origFrame.StreamID, loadedFrame.StreamID)
			}
		}
	}
}

// TestLoadJSON_FileNotFound tests error handling for non-existent files.
func TestLoadJSON_FileNotFound(t *testing.T) {
	_, err := LoadJSON("/nonexistent/path/to/file.json")
	if err == nil {
		t.Fatal("Expected error for non-existent file, got nil")
	}
}

// TestSaveJSON_InvalidPath tests error handling for invalid paths.
func TestSaveJSON_InvalidPath(t *testing.T) {
	capture := model.NewCapture()
	err := SaveJSON(capture, "/invalid/nonexistent/directory/file.json")
	if err == nil {
		t.Fatal("Expected error for invalid path, got nil")
	}
}

// contains is a helper function to check if a string contains a substring.
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(substr) == 0 ||
		(len(s) > 0 && (s[:len(substr)] == substr || contains(s[1:], substr))))
}
