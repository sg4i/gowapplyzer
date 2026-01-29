package analyzer

import (
	"strings"

	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
)

// matchHeaders matches HTTP headers against compiled fingerprints.
func matchHeaders(headers map[string]string, technologies fingerprint.CompiledTechnologies) []MatchResult {
	var results []MatchResult

	for name, tech := range technologies {
		for headerName, pattern := range tech.Headers {
			headerValue, ok := headers[strings.ToLower(headerName)]
			if !ok {
				continue
			}

			matched, version := pattern.Match(headerValue)
			if matched {
				results = append(results, MatchResult{
					Name:       name,
					Version:    version,
					Confidence: pattern.GetConfidence(),
				})
				// Also add implied technologies
				for _, implied := range tech.Implies {
					results = append(results, MatchResult{
						Name:       implied,
						Confidence: pattern.GetConfidence(),
					})
				}
				break // One match per technology is enough
			}
		}
	}

	return results
}

// normalizeHeaders converts headers to a normalized map.
func normalizeHeaders(headers map[string][]string) map[string]string {
	normalized := make(map[string]string, len(headers))
	for key, values := range headers {
		if len(values) > 0 {
			// Join multiple values and lowercase
			normalized[strings.ToLower(key)] = strings.ToLower(strings.Join(values, ", "))
		}
	}
	return normalized
}
