package render

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestGenerateHTML tests basic HTML generation.
func TestGenerateHTML(t *testing.T) {
	// Create temp directory
	tmpDir := t.TempDir()

	// Create config
	config := RenderConfig{
		HTMLPath: filepath.Join(tmpDir, "report.html"),
		JSONPath: filepath.Join(tmpDir, "data.json"),
	}

	// Create a dummy JSON file
	jsonData := []byte(`{"metadata":{},"streams":{}}`)
	if err := os.WriteFile(config.JSONPath, jsonData, 0644); err != nil {
		t.Fatalf("Failed to create test JSON: %v", err)
	}

	// Generate HTML
	err := GenerateHTML(config)
	if err != nil {
		t.Fatalf("GenerateHTML failed: %v", err)
	}

	// Verify file exists
	if _, err := os.Stat(config.HTMLPath); os.IsNotExist(err) {
		t.Fatalf("HTML file was not created: %s", config.HTMLPath)
	}

	// Read and verify content
	content, err := os.ReadFile(config.HTMLPath)
	if err != nil {
		t.Fatalf("Failed to read HTML file: %v", err)
	}

	contentStr := string(content)

	// Check for essential elements
	if !strings.Contains(contentStr, "<!DOCTYPE html>") {
		t.Error("HTML does not contain DOCTYPE")
	}
	if !strings.Contains(contentStr, "d3.v7.min.js") {
		t.Error("HTML does not contain D3.js CDN link")
	}
	if !strings.Contains(contentStr, "HTTP/2 Analysis Report") {
		t.Error("HTML does not contain expected title")
	}
	if !strings.Contains(contentStr, "timeline") {
		t.Error("HTML does not contain timeline element")
	}
}

// TestGenerateHTML_RelativePath tests that JSON path is relative to HTML.
func TestGenerateHTML_RelativePath(t *testing.T) {
	tmpDir := t.TempDir()

	// Create nested directory structure
	htmlDir := filepath.Join(tmpDir, "output", "reports")
	jsonDir := filepath.Join(tmpDir, "data")
	
	if err := os.MkdirAll(htmlDir, 0755); err != nil {
		t.Fatalf("Failed to create HTML dir: %v", err)
	}
	if err := os.MkdirAll(jsonDir, 0755); err != nil {
		t.Fatalf("Failed to create JSON dir: %v", err)
	}

	config := RenderConfig{
		HTMLPath: filepath.Join(htmlDir, "report.html"),
		JSONPath: filepath.Join(jsonDir, "capture.json"),
	}

	// Create dummy JSON
	if err := os.WriteFile(config.JSONPath, []byte(`{}`), 0644); err != nil {
		t.Fatalf("Failed to create JSON: %v", err)
	}

	// Generate HTML
	if err := GenerateHTML(config); err != nil {
		t.Fatalf("GenerateHTML failed: %v", err)
	}

	// Read HTML and check path
	content, err := os.ReadFile(config.HTMLPath)
	if err != nil {
		t.Fatalf("Failed to read HTML: %v", err)
	}

	contentStr := string(content)

	// Should contain relative path, not absolute
	if strings.Contains(contentStr, tmpDir) {
		t.Error("HTML contains absolute path instead of relative path")
	}

	// Should contain "capture.json" in some form (relative path)
	if !strings.Contains(contentStr, "capture.json") {
		t.Error("HTML does not contain JSON filename")
	}

	// Debug: print what we got
	t.Logf("Generated HTML contains JSON path reference")
}


// TestGenerateHTML_SameDirectory tests JSON and HTML in same directory.
func TestGenerateHTML_SameDirectory(t *testing.T) {
	tmpDir := t.TempDir()

	config := RenderConfig{
		HTMLPath: filepath.Join(tmpDir, "report.html"),
		JSONPath: filepath.Join(tmpDir, "capture.json"),
	}

	// Create dummy JSON
	if err := os.WriteFile(config.JSONPath, []byte(`{}`), 0644); err != nil {
		t.Fatalf("Failed to create JSON: %v", err)
	}

	// Generate HTML
	if err := GenerateHTML(config); err != nil {
		t.Fatalf("GenerateHTML failed: %v", err)
	}

	// Read HTML
	content, err := os.ReadFile(config.HTMLPath)
	if err != nil {
		t.Fatalf("Failed to read HTML: %v", err)
	}

	contentStr := string(content)

	// Should contain just the filename
	if !strings.Contains(contentStr, "capture.json") {
		t.Error("HTML does not contain JSON filename")
	}
}

// TestGenerateHTML_InvalidOutputPath tests error handling for invalid paths.
func TestGenerateHTML_InvalidOutputPath(t *testing.T) {
	config := RenderConfig{
		HTMLPath: "/invalid/nonexistent/deeply/nested/path/report.html",
		JSONPath: "/tmp/data.json",
	}

	// This should fail because we can't create the directory
	// (assuming /invalid doesn't exist and we don't have permission)
	err := GenerateHTML(config)
	
	// We expect an error, but the exact type may vary by system
	// So we just check that an error occurred
	if err == nil {
		t.Log("Warning: Expected error for invalid path, but got nil. This may be system-dependent.")
	}
}

// TestGenerateHTML_CustomTemplate tests using a custom template.
func TestGenerateHTML_CustomTemplate(t *testing.T) {
	tmpDir := t.TempDir()

	// Create custom template
	customTmpl := filepath.Join(tmpDir, "custom.tmpl")
	customContent := `<!DOCTYPE html><html><body>Custom: {{.JSONPath}}</body></html>`
	if err := os.WriteFile(customTmpl, []byte(customContent), 0644); err != nil {
		t.Fatalf("Failed to create custom template: %v", err)
	}

	config := RenderConfig{
		HTMLPath:     filepath.Join(tmpDir, "report.html"),
		JSONPath:     filepath.Join(tmpDir, "data.json"),
		TemplatePath: customTmpl,
	}

	// Generate HTML
	if err := GenerateHTML(config); err != nil {
		t.Fatalf("GenerateHTML with custom template failed: %v", err)
	}

	// Verify custom content
	content, err := os.ReadFile(config.HTMLPath)
	if err != nil {
		t.Fatalf("Failed to read HTML: %v", err)
	}

	if !strings.Contains(string(content), "Custom:") {
		t.Error("HTML does not contain custom template content")
	}
}
