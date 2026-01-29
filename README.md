# gowapplyzer

A Go library for web application fingerprinting that identifies technologies used on websites.

## Features

- Identifies CMS, frameworks, analytics, and other technologies
- Uses PCRE2 regex via gopcre2 for pattern matching
- Supports embedded and external fingerprint data
- Thread-safe analyzer for concurrent usage

## Installation

```bash
go get github.com/sg4i/gowapplyzer
```

## Quick Start

```go
package main

import (
    "fmt"
    "io"
    "net/http"
    "os"

    "github.com/sg4i/gowapplyzer/pkg/analyzer"
)

func main() {
    a, _ := analyzer.New()
    defer a.Free()

    // Load fingerprints
    data, _ := os.ReadFile("fingerprints.json")
    a.LoadTechnologies(data)

    // Analyze a website
    resp, _ := http.Get("https://example.com")
    body, _ := io.ReadAll(resp.Body)
    resp.Body.Close()

    result := a.Analyze(&analyzer.Input{
        URL:     "https://example.com",
        Headers: resp.Header,
        Body:    body,
    })

    for _, tech := range result.Technologies {
        fmt.Printf("%s %s (%d%%)\n", tech.Name, tech.Version, tech.Confidence)
    }
}
```

## Documentation

See [docs/](docs/) for detailed documentation:
- [Architecture](docs/architecture.md)
- [API Guide](docs/api.md)
- [Fingerprint Schema](docs/fingerprint-schema.md)

## License

MIT
