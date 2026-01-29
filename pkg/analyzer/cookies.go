package analyzer

import (
	"net/http"
	"strings"

	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
)

// matchCookies matches cookies against compiled fingerprints.
func matchCookies(cookies map[string]string, technologies fingerprint.CompiledTechnologies) []MatchResult {
	var results []MatchResult

	for name, tech := range technologies {
		for cookieName, pattern := range tech.Cookies {
			cookieValue, ok := cookies[cookieName]
			if !ok {
				continue
			}

			matched, version := pattern.Match(cookieValue)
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
				break
			}
		}
	}

	return results
}

// parseCookiesFromHeaders extracts cookies from Set-Cookie headers.
func parseCookiesFromHeaders(headers map[string]string) map[string]string {
	cookies := make(map[string]string)

	setCookie, ok := headers["set-cookie"]
	if !ok {
		return cookies
	}

	// Split by common delimiters
	for _, part := range strings.Split(setCookie, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}

		// Handle cookie attributes
		if strings.Contains(part, ";") {
			subparts := strings.Split(part, ";")
			for _, sp := range subparts {
				sp = strings.TrimSpace(sp)
				if idx := strings.Index(sp, "="); idx > 0 {
					key := sp[:idx]
					val := sp[idx+1:]
					// Skip known attributes
					keyLower := strings.ToLower(key)
					if keyLower != "path" && keyLower != "domain" && keyLower != "expires" &&
						keyLower != "max-age" && keyLower != "secure" && keyLower != "httponly" &&
						keyLower != "samesite" {
						cookies[key] = val
					}
				}
			}
		} else if idx := strings.Index(part, "="); idx > 0 {
			cookies[part[:idx]] = part[idx+1:]
		}
	}

	return cookies
}

// parseCookiesFromHTTP extracts cookies from http.Cookie slice.
func parseCookiesFromHTTP(httpCookies []*http.Cookie) map[string]string {
	cookies := make(map[string]string)
	for _, c := range httpCookies {
		if c != nil {
			cookies[c.Name] = c.Value
		}
	}
	return cookies
}
