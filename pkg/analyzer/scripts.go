package analyzer

import (
	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
)

// matchScriptSrcs matches script src URLs against compiled fingerprints.
func matchScriptSrcs(scriptSrcs []string, technologies fingerprint.CompiledTechnologies) []MatchResult {
	var results []MatchResult

	for name, tech := range technologies {
		for _, src := range scriptSrcs {
			for _, pattern := range tech.ScriptSrc {
				matched, version := pattern.Match(src)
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

// matchScripts matches inline script content against compiled fingerprints.
func matchScripts(scriptContent string, technologies fingerprint.CompiledTechnologies) []MatchResult {
	var results []MatchResult

	for name, tech := range technologies {
		for _, pattern := range tech.Scripts {
			matched, version := pattern.Match(scriptContent)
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
