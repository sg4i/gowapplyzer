# gowapplyzer API Guide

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

    "github.com/sg4i/gowapplyzer/pkg/analyzer"
)

func main() {
    // Create analyzer with embedded fingerprints
    a, err := analyzer.New()
    if err != nil {
        panic(err)
    }

    // Fetch a website
    resp, err := http.Get("https://example.com")
    if err != nil {
        panic(err)
    }
    defer resp.Body.Close()
    body, _ := io.ReadAll(resp.Body)

    // Analyze
    result := a.Analyze(&analyzer.Input{
        URL:     resp.Request.URL.String(),
        Headers: resp.Header,
        Body:    body,
    })

    // Print detected technologies
    for _, tech := range result.Technologies {
        fmt.Printf("%s %s (confidence: %d%%)\n",
            tech.Name, tech.Version, tech.Confidence)
    }
}
```

## Core Types

### Analyzer

The main fingerprinting engine.

### Input

HTTP response data to analyze: URL, Headers, Body, Cookies.

### Result

Detection results containing matched Technologies and page Title.

### DetectedTechnology

A matched technology with Name, Version, Confidence, Categories, Website, Description, Icon, and CPE.

## Performance Tips

1. Reuse Analyzer: Create one instance and reuse it
2. Concurrent Analysis: Analyzer is thread-safe
3. Limit Body Size: Consider limiting body size before analysis
