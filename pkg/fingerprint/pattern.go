package fingerprint

import (
	"strings"

	"github.com/sg4i/gopcre2"
)

// Pattern wraps a PCRE2 regex with version/confidence metadata.
type Pattern struct {
	regex      *gopcre2.Regex
	rawPattern string
	Version    string // Version extraction template (e.g., "\\1")
	Confidence int    // Match confidence (default 100)
	SkipRegex  bool   // True if pattern is empty (existence check only)
}

// Parse parses a wappalyzer pattern string.
// Format: pattern\;version:\1\;confidence:50
func Parse(pattern string) (*Pattern, error) {
	p := &Pattern{
		Confidence: 100,
		rawPattern: pattern,
	}

	// Split by escaped semicolons
	parts := strings.Split(pattern, "\\;")

	if len(parts) == 0 || parts[0] == "" {
		p.SkipRegex = true
		return p, nil
	}

	// Process each part
	for i, part := range parts {
		if i == 0 {
			// First part is the regex pattern
			regexPattern := part

			// Limit quantifiers to prevent ReDoS
			regexPattern = limitQuantifiers(regexPattern)

			// Compile the pattern with case-insensitive flag
			opts := gopcre2.DefaultOptions()
			opts.CaseSensitive = false

			regex, err := gopcre2.Compile(regexPattern, opts)
			if err != nil {
				return nil, err
			}
			p.regex = regex
		} else {
			// Parse key:value pairs
			kv := strings.SplitN(part, ":", 2)
			if len(kv) != 2 {
				continue
			}

			key := strings.TrimSpace(kv[0])
			value := strings.TrimSpace(kv[1])

			switch key {
			case "version":
				p.Version = value
			case "confidence":
				conf := parseConfidence(value)
				if conf > 0 {
					p.Confidence = conf
				}
			}
		}
	}

	return p, nil
}

// limitQuantifiers replaces unbounded quantifiers with bounded ones to prevent ReDoS.
func limitQuantifiers(pattern string) string {
	// Save escaped plus signs
	pattern = strings.ReplaceAll(pattern, "\\+", "__ESCAPED_PLUS__")

	// Replace unbounded quantifiers
	pattern = strings.ReplaceAll(pattern, "+", "{1,250}")
	pattern = strings.ReplaceAll(pattern, "*", "{0,250}")

	// Restore escaped plus signs
	pattern = strings.ReplaceAll(pattern, "__ESCAPED_PLUS__", "\\+")

	return pattern
}

// parseConfidence parses a confidence value from a string.
func parseConfidence(s string) int {
	var conf int
	for _, c := range s {
		if c >= '0' && c <= '9' {
			conf = conf*10 + int(c-'0')
		} else {
			break
		}
	}
	if conf > 100 {
		conf = 100
	}
	return conf
}

// Match tests if the pattern matches and extracts version.
func (p *Pattern) Match(input string) (matched bool, version string) {
	if p.SkipRegex {
		return true, ""
	}

	if p.regex == nil {
		return false, ""
	}

	result := p.regex.FindSubmatchString(input)
	if !result.Matched {
		return false, ""
	}

	// Extract version if template is provided
	if p.Version != "" {
		version = ExtractVersion(p.Version, result.AllGroupsString())
	}

	return true, version
}

// MatchBytes tests if the pattern matches byte slice input.
func (p *Pattern) MatchBytes(input []byte) (matched bool, version string) {
	if p.SkipRegex {
		return true, ""
	}

	if p.regex == nil {
		return false, ""
	}

	result := p.regex.FindSubmatch(input)
	if !result.Matched {
		return false, ""
	}

	// Extract version if template is provided
	if p.Version != "" {
		version = ExtractVersion(p.Version, result.AllGroupsString())
	}

	return true, version
}

// GetConfidence returns the pattern's confidence value.
func (p *Pattern) GetConfidence() int {
	return p.Confidence
}

// GetRawPattern returns the original pattern string.
func (p *Pattern) GetRawPattern() string {
	return p.rawPattern
}

// Free releases resources associated with the pattern.
func (p *Pattern) Free() {
	if p.regex != nil {
		p.regex.Free()
		p.regex = nil
	}
}
