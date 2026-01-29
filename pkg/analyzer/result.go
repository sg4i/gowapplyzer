// Package analyzer provides the core fingerprinting engine.
package analyzer

import (
	"net/http"
)

// Input contains HTTP response data to analyze.
type Input struct {
	URL     string              // Request URL
	Headers map[string][]string // HTTP response headers
	Body    []byte              // Response body
	Cookies []*http.Cookie      // Parsed cookies (optional)
}

// Result contains fingerprinting results.
type Result struct {
	Technologies []DetectedTechnology // Matched technologies
	Title        string               // Page title (if HTML)
}

// DetectedTechnology represents a matched technology.
type DetectedTechnology struct {
	Name        string   // Technology name
	Version     string   // Detected version (if available)
	Confidence  int      // Match confidence (0-100)
	Categories  []string // Technology categories
	Website     string   // Technology website
	Description string   // Technology description
	Icon        string   // Icon filename
	CPE         string   // Common Platform Enumeration
}

// MatchResult holds intermediate match results.
type MatchResult struct {
	Name       string
	Version    string
	Confidence int
}

// UniqueResults tracks unique technology matches with confidence aggregation.
type UniqueResults struct {
	results map[string]*matchData
}

type matchData struct {
	version    string
	confidence int
}

// NewUniqueResults creates a new UniqueResults.
func NewUniqueResults() *UniqueResults {
	return &UniqueResults{
		results: make(map[string]*matchData),
	}
}

// Add adds or updates a match result.
func (u *UniqueResults) Add(name, version string, confidence int) {
	if existing, ok := u.results[name]; ok {
		// Accumulate confidence, cap at 100
		newConf := existing.confidence + confidence
		if newConf > 100 {
			newConf = 100
		}
		existing.confidence = newConf

		// Keep first non-empty version
		if existing.version == "" && version != "" {
			existing.version = version
		}
	} else {
		u.results[name] = &matchData{
			version:    version,
			confidence: confidence,
		}
	}
}

// GetResults returns all match results.
func (u *UniqueResults) GetResults() []MatchResult {
	results := make([]MatchResult, 0, len(u.results))
	for name, data := range u.results {
		if data.confidence > 0 {
			results = append(results, MatchResult{
				Name:       name,
				Version:    data.version,
				Confidence: data.confidence,
			})
		}
	}
	return results
}

// Has returns true if the technology is already matched.
func (u *UniqueResults) Has(name string) bool {
	_, ok := u.results[name]
	return ok
}

// Get returns the match data for a technology.
func (u *UniqueResults) Get(name string) (version string, confidence int, ok bool) {
	if data, exists := u.results[name]; exists {
		return data.version, data.confidence, true
	}
	return "", 0, false
}
