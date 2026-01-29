package analyzer

import (
	"strings"

	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
)

// matchMeta matches meta tags against compiled fingerprints.
func matchMeta(metaTags map[string]string, technologies fingerprint.CompiledTechnologies) []MatchResult {
	var results []MatchResult

	for name, tech := range technologies {
		for metaName, patterns := range tech.Meta {
			metaValue, ok := metaTags[strings.ToLower(metaName)]
			if !ok {
				continue
			}

			for _, pattern := range patterns {
				matched, version := pattern.Match(metaValue)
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
	}

	return results
}

// matchMetaKeyValue matches a single meta tag key-value pair.
func matchMetaKeyValue(key, value string, technologies fingerprint.CompiledTechnologies) []MatchResult {
	var results []MatchResult
	keyLower := strings.ToLower(key)

	for name, tech := range technologies {
		patterns, ok := tech.Meta[keyLower]
		if !ok {
			continue
		}

		for _, pattern := range patterns {
			matched, version := pattern.Match(value)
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
