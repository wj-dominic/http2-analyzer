// Package render provides functionality for generating HTML reports from HTTP/2 capture data.
package render

import (
	_ "embed"
	"html/template"
	"os"
	"path/filepath"
)

//go:embed templates/report.html.tmpl
var reportTemplate string

// RenderConfig contains configuration for HTML report generation.
type RenderConfig struct {
	HTMLPath     string // Path where the HTML report will be written
	JSONPath     string // Path to the JSON capture file
	TemplatePath string // Optional: custom template path (empty = use embedded)
}

// TemplateData contains data passed to the HTML template.
type TemplateData struct {
	JSONPath string // Relative path from HTML to JSON file
	Title    string // Report title
}

// GenerateHTML generates an HTML report from a JSON capture file.
// The JSON path in the HTML will be relative to the HTML file location.
//
// Parameters:
//   - config: Configuration specifying input JSON and output HTML paths
//
// Returns:
//   - error: nil on success, or an error if template parsing or file generation fails
//
// Example:
//
//	config := RenderConfig{
//	    HTMLPath: "output/report.html",
//	    JSONPath: "output/capture.json",
//	}
//	err := GenerateHTML(config)
//	if err != nil {
//	    log.Fatal(err)
//	}
func GenerateHTML(config RenderConfig) error {
	// Parse template
	var tmpl *template.Template
	var err error

	if config.TemplatePath != "" {
		// Use custom template
		tmpl, err = template.ParseFiles(config.TemplatePath)
	} else {
		// Use embedded template
		tmpl, err = template.New("report").Parse(reportTemplate)
	}
	if err != nil {
		return err
	}

	// Create output directory if needed
	outputDir := filepath.Dir(config.HTMLPath)
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}

	// Create HTML file
	file, err := os.Create(config.HTMLPath)
	if err != nil {
		return err
	}
	defer file.Close()

	// Calculate relative path from HTML to JSON
	htmlDir := filepath.Dir(config.HTMLPath)
	relPath, err := filepath.Rel(htmlDir, config.JSONPath)
	if err != nil {
		// If relative path calculation fails, use absolute path
		relPath = config.JSONPath
	}

	// Prepare template data
	data := TemplateData{
		JSONPath: relPath,
		Title:    "HTTP/2 Analysis Report",
	}

	// Execute template
	return tmpl.Execute(file, data)
}
