package analyzer

import (
	"encoding/json"
	"os"
	"strings"

	"github.com/sg4i/gowapplyzer/pkg/category"
	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
	"github.com/sg4i/gowapplyzer/pkg/utils"
)

// Analyzer is the main fingerprinting engine.
type Analyzer struct {
	technologies fingerprint.CompiledTechnologies
	categories   *category.Registry
	options      Options
}

// Options configures analyzer behavior.
type Options struct {
	IncludeImplies bool // Include implied technologies
	MinConfidence  int  // Minimum confidence threshold
	MaxMatches     int  // Maximum matches to return (0 = unlimited)
}

// DefaultOptions returns default analyzer options.
func DefaultOptions() Options {
	return Options{
		IncludeImplies: true,
		MinConfidence:  0,
		MaxMatches:     0,
	}
}

// New creates a new Analyzer with default options.
// Note: Requires embedded data files to be present.
func New() (*Analyzer, error) {
	return NewWithOptions(DefaultOptions())
}

// NewWithOptions creates a new Analyzer with custom options.
func NewWithOptions(opts Options) (*Analyzer, error) {
	a := &Analyzer{
		technologies: make(fingerprint.CompiledTechnologies),
		categories:   category.NewRegistry(),
		options:      opts,
	}
	return a, nil
}

// NewFromFile creates an Analyzer from external fingerprint files.
func NewFromFile(fingerprintsPath string, opts ...Options) (*Analyzer, error) {
	var options Options
	if len(opts) > 0 {
		options = opts[0]
	} else {
		options = DefaultOptions()
	}

	a := &Analyzer{
		technologies: make(fingerprint.CompiledTechnologies),
		categories:   category.NewRegistry(),
		options:      options,
	}

	// Load technologies from file
	data, err := os.ReadFile(fingerprintsPath)
	if err != nil {
		return nil, err
	}

	var technologies fingerprint.Technologies
	if err := json.Unmarshal(data, &technologies); err != nil {
		return nil, err
	}

	// Compile technologies
	compiled, err := fingerprint.CompileAll(technologies)
	if err != nil {
		return nil, err
	}
	a.technologies = compiled

	return a, nil
}

// LoadTechnologies loads and compiles technologies from JSON data.
func (a *Analyzer) LoadTechnologies(data []byte) error {
	var technologies fingerprint.Technologies
	if err := json.Unmarshal(data, &technologies); err != nil {
		return err
	}

	compiled, err := fingerprint.CompileAll(technologies)
	if err != nil {
		return err
	}
	a.technologies = compiled
	return nil
}

// LoadCategories loads categories from JSON data.
func (a *Analyzer) LoadCategories(data []byte) error {
	return a.categories.LoadCategories(data)
}

// Analyze performs fingerprinting on HTTP response data.
func (a *Analyzer) Analyze(input *Input) *Result {
	result := &Result{
		Technologies: make([]DetectedTechnology, 0),
	}

	if input == nil {
		return result
	}

	uniqueResults := NewUniqueResults()

	// Normalize headers
	normalizedHeaders := normalizeHeaders(input.Headers)

	// Check if content is HTML
	contentType := normalizedHeaders["content-type"]
	isHTML := strings.Contains(contentType, "text/html")

	// Match headers
	for _, match := range matchHeaders(normalizedHeaders, a.technologies) {
		uniqueResults.Add(match.Name, match.Version, match.Confidence)
	}

	// Match cookies from headers
	cookies := parseCookiesFromHeaders(normalizedHeaders)
	if len(input.Cookies) > 0 {
		// Merge with explicit cookies
		for k, v := range parseCookiesFromHTTP(input.Cookies) {
			cookies[k] = v
		}
	}
	for _, match := range matchCookies(cookies, a.technologies) {
		uniqueResults.Add(match.Name, match.Version, match.Confidence)
	}

	// Match body content
	if len(input.Body) > 0 {
		for _, match := range matchBody(input.Body, a.technologies) {
			uniqueResults.Add(match.Name, match.Version, match.Confidence)
		}

		// Parse HTML for meta tags and scripts
		if isHTML {
			htmlInfo := utils.ParseHTML(input.Body)
			result.Title = htmlInfo.Title

			// Match meta tags
			for _, match := range matchMeta(htmlInfo.MetaTags, a.technologies) {
				uniqueResults.Add(match.Name, match.Version, match.Confidence)
			}

			// Match script sources
			for _, match := range matchScriptSrcs(htmlInfo.ScriptSrcs, a.technologies) {
				uniqueResults.Add(match.Name, match.Version, match.Confidence)
			}
		}
	}

	// Match URL patterns
	if input.URL != "" {
		for _, match := range a.matchURL(input.URL) {
			uniqueResults.Add(match.Name, match.Version, match.Confidence)
		}
	}

	// Convert to detected technologies
	for _, match := range uniqueResults.GetResults() {
		if match.Confidence < a.options.MinConfidence {
			continue
		}

		tech := DetectedTechnology{
			Name:       match.Name,
			Version:    match.Version,
			Confidence: match.Confidence,
		}

		// Add metadata from compiled technology
		if compiled, ok := a.technologies[match.Name]; ok {
			tech.Website = compiled.Website
			tech.Description = compiled.Description
			tech.Icon = compiled.Icon
			tech.CPE = compiled.CPE
			tech.Categories = a.categories.GetCategoryNames(compiled.Cats)
		}

		result.Technologies = append(result.Technologies, tech)

		if a.options.MaxMatches > 0 && len(result.Technologies) >= a.options.MaxMatches {
			break
		}
	}

	return result
}

// matchURL matches URL against compiled fingerprints.
func (a *Analyzer) matchURL(url string) []MatchResult {
	var results []MatchResult

	for name, tech := range a.technologies {
		for _, pattern := range tech.URL {
			matched, version := pattern.Match(url)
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

// GetTechnologyInfo returns information about a specific technology.
func (a *Analyzer) GetTechnologyInfo(name string) *DetectedTechnology {
	tech, ok := a.technologies[name]
	if !ok {
		return nil
	}

	return &DetectedTechnology{
		Name:        name,
		Categories:  a.categories.GetCategoryNames(tech.Cats),
		Website:     tech.Website,
		Description: tech.Description,
		Icon:        tech.Icon,
		CPE:         tech.CPE,
	}
}

// TechnologyCount returns the number of loaded technologies.
func (a *Analyzer) TechnologyCount() int {
	return len(a.technologies)
}

// Free releases resources associated with the analyzer.
func (a *Analyzer) Free() {
	a.technologies.Free()
}
