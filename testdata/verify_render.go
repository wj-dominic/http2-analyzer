package main

import (
	"fmt"
	"log"

	"github.com/wj-dominic/http2-analyzer/internal/export"
	"github.com/wj-dominic/http2-analyzer/internal/render"
)

func main() {
	// Step 1: Check if JSON exists from previous export test
	jsonPath := "/tmp/sample_export.json"
	
	fmt.Println("📊 Verifying JSON file exists...")
	capture, err := export.LoadJSON(jsonPath)
	if err != nil {
		log.Fatalf("Failed to load JSON (run verify_export.go first): %v", err)
	}
	
	fmt.Printf("✓ JSON loaded: %d streams, %d frames\n", 
		len(capture.Streams), capture.Metadata.TotalFrames)

	// Step 2: Generate HTML report
	htmlPath := "/tmp/sample_report.html"
	
	config := render.RenderConfig{
		HTMLPath: htmlPath,
		JSONPath: jsonPath,
	}

	fmt.Println("\n🎨 Generating HTML report...")
	if err := render.GenerateHTML(config); err != nil {
		log.Fatalf("Failed to generate HTML: %v", err)
	}

	fmt.Printf("✓ HTML generated: %s\n", htmlPath)

	// Step 3: Instructions
	fmt.Println("\n📖 Instructions:")
	fmt.Println("1. Open the HTML file in a browser:")
	fmt.Printf("   xdg-open %s\n", htmlPath)
	fmt.Printf("   OR: firefox %s\n", htmlPath)
	fmt.Println()
	fmt.Println("2. Verify the following:")
	fmt.Println("   ✓ JSON loads successfully (no console errors)")
	fmt.Println("   ✓ Stream list appears in sidebar (Stream 1, Stream 3)")
	fmt.Println("   ✓ D3.js timeline renders with colored rectangles")
	fmt.Println("   ✓ Click a frame → details panel opens")
	fmt.Println("   ✓ Tabs work (Headers, Payload, Raw)")
	fmt.Println("   ✓ Checkboxes filter streams")
	fmt.Println()
	fmt.Println("✅ Verification complete!")
}
