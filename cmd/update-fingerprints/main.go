// Command update-fingerprints downloads and merges fingerprint data.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
)

const (
	baseURL       = "https://raw.githubusercontent.com/AliasIO/wappalyzer/master/src/technologies"
	categoriesURL = "https://raw.githubusercontent.com/AliasIO/wappalyzer/master/src/categories.json"
)

var alphabetFiles = []string{
	"_.json", "a.json", "b.json", "c.json", "d.json", "e.json", "f.json",
	"g.json", "h.json", "i.json", "j.json", "k.json", "l.json", "m.json",
	"n.json", "o.json", "p.json", "q.json", "r.json", "s.json", "t.json",
	"u.json", "v.json", "w.json", "x.json", "y.json", "z.json",
}

func main() {
	outputDir := flag.String("output", "pkg/loader/data", "Output directory")
	localDir := flag.String("local", "", "Local directory with technology JSON files")
	flag.Parse()

	if err := os.MkdirAll(*outputDir, 0755); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	var technologies map[string]interface{}
	var err error

	if *localDir != "" {
		technologies, err = loadLocalTechnologies(*localDir)
	} else {
		technologies, err = downloadTechnologies()
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	fingerprintsPath := filepath.Join(*outputDir, "fingerprints.json")
	if err := writeJSON(fingerprintsPath, technologies); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Wrote %d technologies to %s\n", len(technologies), fingerprintsPath)
}

func loadLocalTechnologies(dir string) (map[string]interface{}, error) {
	merged := make(map[string]interface{})
	for _, file := range alphabetFiles {
		path := filepath.Join(dir, file)
		data, err := os.ReadFile(path)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, err
		}
		var techs map[string]interface{}
		if err := json.Unmarshal(data, &techs); err != nil {
			return nil, err
		}
		for name, tech := range techs {
			merged[name] = tech
		}
	}
	return merged, nil
}

func downloadTechnologies() (map[string]interface{}, error) {
	merged := make(map[string]interface{})
	for _, file := range alphabetFiles {
		url := baseURL + "/" + file
		fmt.Printf("Downloading %s...\n", file)
		resp, err := http.Get(url)
		if err != nil {
			continue
		}
		defer resp.Body.Close()
		if resp.StatusCode != 200 {
			continue
		}
		data, err := io.ReadAll(resp.Body)
		if err != nil {
			continue
		}
		var techs map[string]interface{}
		if err := json.Unmarshal(data, &techs); err != nil {
			continue
		}
		for name, tech := range techs {
			merged[name] = tech
		}
	}
	return merged, nil
}

func writeJSON(path string, data map[string]interface{}) error {
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sorted := make(map[string]interface{})
	for _, k := range keys {
		sorted[k] = data[k]
	}
	output, err := json.MarshalIndent(sorted, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, output, 0644)
}
