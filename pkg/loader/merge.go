package loader

import (
	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
)

// MergeOptions configures how technologies are merged.
type MergeOptions struct {
	Supersede bool // If true, newer technologies overwrite older ones
}

// Merge combines multiple technology maps into one.
func Merge(base fingerprint.Technologies, additions ...fingerprint.Technologies) fingerprint.Technologies {
	return MergeWithOptions(base, MergeOptions{Supersede: true}, additions...)
}

// MergeWithOptions combines technologies with configurable options.
func MergeWithOptions(base fingerprint.Technologies, opts MergeOptions, additions ...fingerprint.Technologies) fingerprint.Technologies {
	if base == nil {
		base = make(fingerprint.Technologies)
	}

	for _, add := range additions {
		for name, tech := range add {
			if _, exists := base[name]; exists && !opts.Supersede {
				continue
			}
			base[name] = tech
		}
	}

	return base
}

// LoadWithMerge loads technologies from multiple loaders and merges them.
func LoadWithMerge(loaders ...Loader) (fingerprint.Technologies, error) {
	var result fingerprint.Technologies

	for _, loader := range loaders {
		technologies, err := loader.LoadTechnologies()
		if err != nil {
			continue // Skip failed loaders
		}

		if result == nil {
			result = technologies
		} else {
			result = Merge(result, technologies)
		}
	}

	return result, nil
}
