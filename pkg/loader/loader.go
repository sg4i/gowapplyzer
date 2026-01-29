// Package loader provides fingerprint loading functionality.
package loader

import (
	"encoding/json"
	"os"

	"github.com/sg4i/gowapplyzer/pkg/category"
	"github.com/sg4i/gowapplyzer/pkg/fingerprint"
)

// Loader is the interface for loading fingerprints.
type Loader interface {
	LoadTechnologies() (fingerprint.Technologies, error)
	LoadCategories() (category.Categories, error)
}

// LoadResult contains the result of loading fingerprints.
type LoadResult struct {
	Technologies fingerprint.Technologies
	Categories   category.Categories
	Errors       []error
}

// FileLoader loads fingerprints from files.
type FileLoader struct {
	technologiesPath string
	categoriesPath   string
}

// NewFileLoader creates a new FileLoader.
func NewFileLoader(technologiesPath, categoriesPath string) *FileLoader {
	return &FileLoader{
		technologiesPath: technologiesPath,
		categoriesPath:   categoriesPath,
	}
}

// LoadTechnologies loads technologies from a JSON file.
func (l *FileLoader) LoadTechnologies() (fingerprint.Technologies, error) {
	data, err := os.ReadFile(l.technologiesPath)
	if err != nil {
		return nil, err
	}

	var technologies fingerprint.Technologies
	if err := json.Unmarshal(data, &technologies); err != nil {
		return nil, err
	}

	return technologies, nil
}

// LoadCategories loads categories from a JSON file.
func (l *FileLoader) LoadCategories() (category.Categories, error) {
	data, err := os.ReadFile(l.categoriesPath)
	if err != nil {
		return nil, err
	}

	var categories category.Categories
	if err := json.Unmarshal(data, &categories); err != nil {
		return nil, err
	}

	return categories, nil
}

// LoadFromFile loads technologies from a single JSON file path.
func LoadFromFile(path string) (fingerprint.Technologies, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var technologies fingerprint.Technologies
	if err := json.Unmarshal(data, &technologies); err != nil {
		return nil, err
	}

	return technologies, nil
}

// LoadCategoriesFromFile loads categories from a JSON file path.
func LoadCategoriesFromFile(path string) (category.Categories, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var categories category.Categories
	if err := json.Unmarshal(data, &categories); err != nil {
		return nil, err
	}

	return categories, nil
}
