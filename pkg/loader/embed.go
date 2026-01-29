package loader

import (
	"embed"
	"encoding/json"

	"github.com/sg4i/gowapplyzer/pkg/category"
	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
)

//go:embed data/fingerprints.json
//go:embed data/categories.json
var embeddedData embed.FS

// EmbedLoader loads fingerprints from embedded data.
type EmbedLoader struct{}

// NewEmbedLoader creates a new EmbedLoader.
func NewEmbedLoader() *EmbedLoader {
	return &EmbedLoader{}
}

// LoadTechnologies loads technologies from embedded data.
func (l *EmbedLoader) LoadTechnologies() (fingerprint.Technologies, error) {
	data, err := embeddedData.ReadFile("data/fingerprints.json")
	if err != nil {
		return nil, err
	}

	var technologies fingerprint.Technologies
	if err := json.Unmarshal(data, &technologies); err != nil {
		return nil, err
	}

	return technologies, nil
}

// LoadCategories loads categories from embedded data.
func (l *EmbedLoader) LoadCategories() (category.Categories, error) {
	data, err := embeddedData.ReadFile("data/categories.json")
	if err != nil {
		return nil, err
	}

	var categories category.Categories
	if err := json.Unmarshal(data, &categories); err != nil {
		return nil, err
	}

	return categories, nil
}

// LoadTechnologiesFromBytes loads technologies from raw JSON bytes.
func LoadTechnologiesFromBytes(data []byte) (fingerprint.Technologies, error) {
	var technologies fingerprint.Technologies
	if err := json.Unmarshal(data, &technologies); err != nil {
		return nil, err
	}
	return technologies, nil
}

// LoadCategoriesFromBytes loads categories from raw JSON bytes.
func LoadCategoriesFromBytes(data []byte) (category.Categories, error) {
	var categories category.Categories
	if err := json.Unmarshal(data, &categories); err != nil {
		return nil, err
	}
	return categories, nil
}
