// Example usage of gowapplyzer.
package main

import (
	"fmt"
	"io"
	"net/http"
	"os"

	"github.com/sg4i/gowapplyzer/pkg/analyzer"
)

func main() {
	a, err := analyzer.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer a.Free()

	// Load fingerprints
	data, err := os.ReadFile("pkg/loader/data/fingerprints.json")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading fingerprints: %v\n", err)
		os.Exit(1)
	}
	if err := a.LoadTechnologies(data); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	// Load categories
	catData, _ := os.ReadFile("pkg/loader/data/categories.json")
	a.LoadCategories(catData)

	fmt.Printf("Loaded %d technologies\n", a.TechnologyCount())

	url := "https://www.example.com"
	if len(os.Args) > 1 {
		url = os.Args[1]
	}

	fmt.Printf("Analyzing %s...\n\n", url)

	resp, err := http.Get(url)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)

	result := a.Analyze(&analyzer.Input{
		URL:     url,
		Headers: resp.Header,
		Body:    body,
	})

	if result.Title != "" {
		fmt.Printf("Title: %s\n\n", result.Title)
	}

	fmt.Printf("Detected %d technologies:\n", len(result.Technologies))
	for _, tech := range result.Technologies {
		ver := ""
		if tech.Version != "" {
			ver = " " + tech.Version
		}
		fmt.Printf("  - %s%s (%d%%)\n", tech.Name, ver, tech.Confidence)
	}
}
