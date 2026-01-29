package fingerprint

// CompiledTechnology contains pre-compiled patterns for efficient matching.
type CompiledTechnology struct {
	Name        string
	Cats        []int
	Website     string
	Description string
	Icon        string
	CPE         string

	// Compiled patterns
	Cookies   map[string]*Pattern
	Headers   map[string]*Pattern
	HTML      []*Pattern
	Scripts   []*Pattern
	ScriptSrc []*Pattern
	Meta      map[string][]*Pattern
	URL       []*Pattern
	CSS       []*Pattern
	Text      []*Pattern

	// Dependencies
	Implies  []string
	Excludes []string
	Requires []string
}

// Compile compiles a Technology into CompiledTechnology.
func Compile(tech *Technology) (*CompiledTechnology, error) {
	compiled := &CompiledTechnology{
		Name:        tech.Name,
		Cats:        tech.Cats,
		Website:     tech.Website,
		Description: tech.Description,
		Icon:        tech.Icon,
		CPE:         tech.CPE,
		Cookies:     make(map[string]*Pattern),
		Headers:     make(map[string]*Pattern),
		HTML:        make([]*Pattern, 0),
		Scripts:     make([]*Pattern, 0),
		ScriptSrc:   make([]*Pattern, 0),
		Meta:        make(map[string][]*Pattern),
		URL:         make([]*Pattern, 0),
		CSS:         make([]*Pattern, 0),
		Text:        make([]*Pattern, 0),
		Implies:     tech.Implies,
		Excludes:    tech.Excludes,
		Requires:    tech.Requires,
	}

	// Compile cookies patterns
	for name, pattern := range tech.Cookies {
		p, err := Parse(pattern)
		if err != nil {
			continue // Skip invalid patterns
		}
		compiled.Cookies[name] = p
	}

	// Compile headers patterns
	for name, pattern := range tech.Headers {
		p, err := Parse(pattern)
		if err != nil {
			continue
		}
		compiled.Headers[name] = p
	}

	// Compile HTML patterns
	for _, pattern := range tech.HTML {
		p, err := Parse(pattern)
		if err != nil {
			continue
		}
		compiled.HTML = append(compiled.HTML, p)
	}

	// Compile Scripts patterns
	for _, pattern := range tech.Scripts {
		p, err := Parse(pattern)
		if err != nil {
			continue
		}
		compiled.Scripts = append(compiled.Scripts, p)
	}

	// Compile ScriptSrc patterns
	for _, pattern := range tech.ScriptSrc {
		p, err := Parse(pattern)
		if err != nil {
			continue
		}
		compiled.ScriptSrc = append(compiled.ScriptSrc, p)
	}

	// Compile Meta patterns
	metaPatterns := UnmarshalMetaPatterns(tech.Meta)
	for name, patterns := range metaPatterns {
		var compiledPatterns []*Pattern
		for _, pattern := range patterns {
			p, err := Parse(pattern)
			if err != nil {
				continue
			}
			compiledPatterns = append(compiledPatterns, p)
		}
		if len(compiledPatterns) > 0 {
			compiled.Meta[name] = compiledPatterns
		}
	}

	// Compile URL patterns
	for _, pattern := range tech.URL {
		p, err := Parse(pattern)
		if err != nil {
			continue
		}
		compiled.URL = append(compiled.URL, p)
	}

	// Compile CSS patterns
	for _, pattern := range tech.CSS {
		p, err := Parse(pattern)
		if err != nil {
			continue
		}
		compiled.CSS = append(compiled.CSS, p)
	}

	// Compile Text patterns
	for _, pattern := range tech.Text {
		p, err := Parse(pattern)
		if err != nil {
			continue
		}
		compiled.Text = append(compiled.Text, p)
	}

	return compiled, nil
}

// Free releases all resources associated with compiled patterns.
func (ct *CompiledTechnology) Free() {
	for _, p := range ct.Cookies {
		p.Free()
	}
	for _, p := range ct.Headers {
		p.Free()
	}
	for _, p := range ct.HTML {
		p.Free()
	}
	for _, p := range ct.Scripts {
		p.Free()
	}
	for _, p := range ct.ScriptSrc {
		p.Free()
	}
	for _, patterns := range ct.Meta {
		for _, p := range patterns {
			p.Free()
		}
	}
	for _, p := range ct.URL {
		p.Free()
	}
	for _, p := range ct.CSS {
		p.Free()
	}
	for _, p := range ct.Text {
		p.Free()
	}
}

// HasPatterns returns true if the technology has any detection patterns.
func (ct *CompiledTechnology) HasPatterns() bool {
	return len(ct.Cookies) > 0 ||
		len(ct.Headers) > 0 ||
		len(ct.HTML) > 0 ||
		len(ct.Scripts) > 0 ||
		len(ct.ScriptSrc) > 0 ||
		len(ct.Meta) > 0 ||
		len(ct.URL) > 0 ||
		len(ct.CSS) > 0 ||
		len(ct.Text) > 0
}

// CompiledTechnologies is a map of technology name to CompiledTechnology.
type CompiledTechnologies map[string]*CompiledTechnology

// Free releases all resources.
func (ct CompiledTechnologies) Free() {
	for _, tech := range ct {
		tech.Free()
	}
}

// CompileAll compiles all technologies.
func CompileAll(technologies Technologies) (CompiledTechnologies, error) {
	result := make(CompiledTechnologies)
	for name, tech := range technologies {
		compiled, err := Compile(tech)
		if err != nil {
			continue // Skip technologies that fail to compile
		}
		result[name] = compiled
	}
	return result, nil
}
