# gowapplyzer Architecture

## Overview

`gowapplyzer` is a Go library for web application fingerprinting that identifies technologies used on websites by analyzing HTTP response data. It is inspired by [Wappalyzer](https://www.wappalyzer.com/) and uses PCRE2 regex via [gopcre2](https://github.com/sg4i/gopcre2) for pattern matching.

## Project Structure

```
gowapplyzer/
├── go.mod                          # github.com/sg4i/gowapplyzer
├── go.sum
├── README.md
├── docs/
│   ├── architecture.md             # This file
│   ├── api.md                      # API usage guide
│   └── fingerprint-schema.md       # Fingerprint format specification
├── pkg/
│   ├── analyzer/                   # Core analysis engine
│   │   ├── analyzer.go             # Main Analyzer struct
│   │   ├── headers.go              # Header-based detection
│   │   ├── cookies.go              # Cookie-based detection
│   │   ├── body.go                 # HTML body detection
│   │   ├── meta.go                 # Meta tag detection
│   │   ├── scripts.go              # Script source detection
│   │   └── result.go               # Analysis result types
│   ├── fingerprint/                # Fingerprint data structures
│   │   ├── types.go                # Raw fingerprint types
│   │   ├── compiled.go             # Compiled fingerprint types
│   │   ├── pattern.go              # PCRE2 pattern wrapper
│   │   └── version.go              # Version extraction logic
│   ├── loader/                     # Fingerprint loading
│   │   ├── loader.go               # Loader interface & implementation
│   │   ├── embed.go                # Embedded data loading
│   │   ├── file.go                 # File-based loading
│   │   └── merge.go                # Fingerprint merging logic
│   ├── category/                   # Category management
│   │   ├── types.go                # Category types
│   │   └── registry.go             # Category registry
│   └── utils/                      # Utilities
│       ├── html.go                 # HTML parsing utilities
│       └── strings.go              # String utilities
├── internal/
│   └── data/                       # Embedded fingerprint data
│       ├── fingerprints.json       # Merged technology fingerprints
│       └── categories.json         # Category definitions
├── cmd/
│   └── update-fingerprints/        # Tool to update fingerprints
│       └── main.go
└── examples/
    └── main.go                     # Usage examples
```

## Core Components

### 1. Fingerprint Package (`pkg/fingerprint/`)

The fingerprint package defines data structures for technology fingerprints:

- **Technology**: Raw fingerprint data loaded from JSON
- **CompiledTechnology**: Pre-compiled patterns ready for matching
- **Pattern**: PCRE2 regex wrapper with version/confidence metadata

### 2. Analyzer Package (`pkg/analyzer/`)

The analyzer package is the core detection engine:

- **Analyzer**: Main struct that orchestrates fingerprinting
- **Input**: HTTP response data to analyze (headers, body, cookies)
- **Result**: Detection results including matched technologies

Detection is performed by multiple matchers:
- Header matcher: Matches HTTP response headers
- Cookie matcher: Matches Set-Cookie values
- Body matcher: Matches HTML content patterns
- Meta matcher: Matches HTML meta tags
- Script matcher: Matches script src attributes

### 3. Loader Package (`pkg/loader/`)

The loader package handles fingerprint data loading:

- **EmbedLoader**: Loads embedded fingerprints (default)
- **FileLoader**: Loads fingerprints from external files
- **Merge**: Combines multiple fingerprint sources

### 4. Category Package (`pkg/category/`)

The category package manages technology categories:

- **Category**: Category definition (name, priority, groups)
- **Registry**: Category lookup by ID

## Data Flow

```
┌─────────────────────────────────────────────────────────────────┐
│                        Input Data                                │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐           │
│  │ HTTP Headers │  │   Cookies    │  │  HTML Body   │           │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘           │
└─────────┼─────────────────┼─────────────────┼───────────────────┘
          │                 │                 │
          ▼                 ▼                 ▼
┌─────────────────────────────────────────────────────────────────┐
│                     Analyzer Engine                              │
│  ┌──────────────┐  ┌──────────────┐  ┌──────────────┐           │
│  │Header Matcher│  │Cookie Matcher│  │ Body Matcher │           │
│  └──────┬───────┘  └──────┬───────┘  └──────┬───────┘           │
│         │                 │                 │                    │
│         │    ┌────────────┴────────────┐    │                    │
│         │    │  ┌──────────────┐       │    │                    │
│         │    │  │Script Matcher│       │    │                    │
│         │    │  └──────┬───────┘       │    │                    │
│         │    │         │               │    │                    │
│         │    │  ┌──────────────┐       │    │                    │
│         │    │  │ Meta Matcher │       │    │                    │
│         │    │  └──────┬───────┘       │    │                    │
│         │    └─────────┼───────────────┘    │                    │
│         │              │                    │                    │
│         └──────────────┼────────────────────┘                    │
│                        ▼                                         │
│              ┌──────────────────┐                                │
│              │ Result Collector │                                │
│              └────────┬─────────┘                                │
└───────────────────────┼─────────────────────────────────────────┘
                        ▼
              ┌──────────────────┐
              │  Detection Result │
              │  (Technologies)   │
              └──────────────────┘
```

## Key Design Decisions

### 1. PCRE2 via gopcre2

We use `github.com/sg4i/gopcre2` for regex matching because:
- Better compatibility with Wappalyzer's JavaScript regex patterns
- JIT compilation for improved performance
- Support for advanced regex features not in Go's regexp

### 2. Pattern Format

We support Wappalyzer's pattern format: `pattern\;version:\1\;confidence:50`
- Pattern string with `\;` as field separator
- Version extraction using capture group placeholders (`\1`, `\2`, etc.)
- Confidence values (0-100, default 100)

### 3. Fingerprint Loading

- **Embedded**: Default fingerprints are compiled into the binary
- **External**: Support loading from external JSON files
- **Merge**: Can combine embedded and external fingerprints

### 4. Concurrency Safety

- All compiled patterns are immutable after initialization
- Analyzer is safe for concurrent use from multiple goroutines
- No global mutable state

## Dependencies

- `github.com/sg4i/gopcre2` - PCRE2 regex library
- `golang.org/x/net/html` - HTML tokenizer for parsing

## Performance Considerations

1. **Pattern Compilation**: Patterns are compiled once during initialization
2. **JIT Compilation**: PCRE2 JIT is enabled for faster matching
3. **Zero-Copy Matching**: Where possible, we avoid string copies
4. **Early Exit**: Stop matching once high-confidence match is found
