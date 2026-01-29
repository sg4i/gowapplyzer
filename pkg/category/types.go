// Package category provides category management for technology fingerprints.
package category

import (
	"encoding/json"
)

// Category represents a technology category.
type Category struct {
	ID       int    `json:"-"`
	Name     string `json:"name"`
	Priority int    `json:"priority"`
	Groups   []int  `json:"groups"`
}

// Categories is a map of category ID to Category.
type Categories map[int]*Category

// UnmarshalJSON implements json.Unmarshaler for Categories.
func (c *Categories) UnmarshalJSON(data []byte) error {
	// Unmarshal into a map with string keys first
	var raw map[string]*Category
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// Convert string keys to int and set ID
	result := make(Categories)
	for key, cat := range raw {
		var id int
		for _, ch := range key {
			if ch >= '0' && ch <= '9' {
				id = id*10 + int(ch-'0')
			}
		}
		cat.ID = id
		result[id] = cat
	}

	*c = result
	return nil
}

// Group represents a category group.
type Group struct {
	ID   int    `json:"-"`
	Name string `json:"name"`
}

// Groups is a map of group ID to Group.
type Groups map[int]*Group

// UnmarshalJSON implements json.Unmarshaler for Groups.
func (g *Groups) UnmarshalJSON(data []byte) error {
	var raw map[string]*Group
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	result := make(Groups)
	for key, grp := range raw {
		var id int
		for _, ch := range key {
			if ch >= '0' && ch <= '9' {
				id = id*10 + int(ch-'0')
			}
		}
		grp.ID = id
		result[id] = grp
	}

	*g = result
	return nil
}
