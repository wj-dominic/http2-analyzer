package parser

import (
	"strings"
	"testing"

	"github.com/wj-dominic/http2-analyzer/internal/model"
)

func TestJSONParser_Name(t *testing.T) {
	parser := NewJSONParser()
	if parser.Name() != "json" {
		t.Errorf("Expected name 'json', got '%s'", parser.Name())
	}
}

func TestJSONParser_CanParse(t *testing.T) {
	parser := NewJSONParser()

	tests := []struct {
		name  string
		frame *model.Frame
		want  bool
	}{
		{
			name: "JSON DATA frame",
			frame: &model.Frame{
				Type: "DATA",
				Headers: map[string]string{
					"content-type": "application/json",
				},
			},
			want: true,
		},
		{
			name: "JSON with charset",
			frame: &model.Frame{
				Type: "DATA",
				Headers: map[string]string{
					"content-type": "application/json; charset=utf-8",
				},
			},
			want: true,
		},
		{
			name: "Non-DATA frame",
			frame: &model.Frame{
				Type: "HEADERS",
				Headers: map[string]string{
					"content-type": "application/json",
				},
			},
			want: false,
		},
		{
			name: "Non-JSON content-type",
			frame: &model.Frame{
				Type: "DATA",
				Headers: map[string]string{
					"content-type": "text/html",
				},
			},
			want: false,
		},
		{
			name: "No headers",
			frame: &model.Frame{
				Type: "DATA",
			},
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := parser.CanParse(tt.frame)
			if got != tt.want {
				t.Errorf("CanParse() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestJSONParser_Parse(t *testing.T) {
	parser := NewJSONParser()

	tests := []struct {
		name        string
		frame       *model.Frame
		wantType    string
		wantErr     bool
		checkData   func(interface{}) bool
	}{
		{
			name: "Simple JSON object",
			frame: &model.Frame{
				Type:       "DATA",
				RawPayload: []byte(`{"key":"value","number":42}`),
			},
			wantType: "json",
			wantErr:  false,
			checkData: func(data interface{}) bool {
				m, ok := data.(map[string]interface{})
				if !ok {
					return false
				}
				return m["key"] == "value" && m["number"] == float64(42)
			},
		},
		{
			name: "JSON array",
			frame: &model.Frame{
				Type:       "DATA",
				RawPayload: []byte(`[1,2,3]`),
			},
			wantType: "json",
			wantErr:  false,
			checkData: func(data interface{}) bool {
				arr, ok := data.([]interface{})
				return ok && len(arr) == 3
			},
		},
		{
			name: "Invalid JSON",
			frame: &model.Frame{
				Type:       "DATA",
				RawPayload: []byte(`{invalid}`),
			},
			wantErr: true,
		},
		{
			name: "Empty payload",
			frame: &model.Frame{
				Type:       "DATA",
				RawPayload: []byte(``),
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parser.Parse(tt.frame)

			if tt.wantErr {
				if err == nil {
					t.Error("Parse() expected error, got nil")
				}
				return
			}

			if err != nil {
				t.Fatalf("Parse() unexpected error: %v", err)
			}

			if got.Type != tt.wantType {
				t.Errorf("ParsedPayload.Type = %v, want %v", got.Type, tt.wantType)
			}

			if tt.checkData != nil && !tt.checkData(got.Data) {
				t.Errorf("ParsedPayload.Data validation failed: %v", got.Data)
			}

			if got.DisplayHTML == "" {
				t.Error("ParsedPayload.DisplayHTML should not be empty")
			}

			if !strings.Contains(got.DisplayHTML, "json-viewer") {
				t.Error("DisplayHTML should contain 'json-viewer' class")
			}
		})
	}
}

func TestJSONParser_Parse_PrettyPrint(t *testing.T) {
	parser := NewJSONParser()

	frame := &model.Frame{
		Type:       "DATA",
		RawPayload: []byte(`{"nested":{"key":"value"},"array":[1,2,3]}`),
	}

	result, err := parser.Parse(frame)
	if err != nil {
		t.Fatalf("Parse() error: %v", err)
	}

	// Check that DisplayHTML contains formatted JSON
	if !strings.Contains(result.DisplayHTML, "nested") {
		t.Error("DisplayHTML should contain 'nested' key")
	}

	t.Logf("DisplayHTML preview:\n%s", result.DisplayHTML)
}
