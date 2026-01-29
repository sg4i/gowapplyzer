package analyzer

import (
	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
	"github.com/sg4i/gowapplyzer/pkg/utils"
)

// matchBody matches HTML body content against compiled fingerprints.
func matchBody(body []byte, technologies fingerprint.CompiledTechnologies) []MatchResult {
	var results []MatchResult

	// Convert to lowercase for matching
	bodyLower := utils.ToLowerBytes(body)
	bodyStr := utils.UnsafeToString(bodyLower)

	for name, tech := range technologies {
		// Match HTML patterns
		for _, pattern := range tech.HTML {
			matched, version := pattern.Match(bodyStr)
			if matched {
				results = append(results, MatchResult{
					Name:       name,
					Version:    version,
					Confidence: pattern.GetConfidence(),
				})
				// Add implied technologies
				for _, implied := range tech.Implies {
					results = append(results, MatchResult{
						Name:       implied,
						Confidence: pattern.GetConfidence(),
					})
				}
				break // One HTML match per technology
			}
		}

		// Match Text patterns (plain text in body)
		for _, pattern := range tech.Text {
			matched, version := pattern.Match(bodyStr)
			if matched {
				results = append(results, MatchResult{
					Name:       name,
					Version:    version,
					Confidence: pattern.GetConfidence(),
				})
				for _, implied := range tech.Implies {
					results = append(results, MatchResult{
						Name:       implied,
						Confidence: pattern.GetConfidence(),
					})
				}
				break
			}
		}
	}

	return results
}
