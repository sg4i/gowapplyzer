package category

import (
	"encoding/json"
	"sync"
)

// Registry manages categories and groups.
type Registry struct {
	categories Categories
	groups     Groups
	mu         sync.RWMutex
}

// NewRegistry creates a new empty Registry.
func NewRegistry() *Registry {
	return &Registry{
		categories: make(Categories),
		groups:     make(Groups),
	}
}

// LoadCategories loads categories from JSON data.
func (r *Registry) LoadCategories(data []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var cats Categories
	if err := json.Unmarshal(data, &cats); err != nil {
		return err
	}
	r.categories = cats
	return nil
}

// LoadGroups loads groups from JSON data.
func (r *Registry) LoadGroups(data []byte) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var groups Groups
	if err := json.Unmarshal(data, &groups); err != nil {
		return err
	}
	r.groups = groups
	return nil
}

// GetCategory returns a category by ID.
func (r *Registry) GetCategory(id int) *Category {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.categories[id]
}

// GetCategoryName returns the name of a category by ID.
func (r *Registry) GetCategoryName(id int) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if cat, ok := r.categories[id]; ok {
		return cat.Name
	}
	return ""
}

// GetCategoryNames returns names for multiple category IDs.
func (r *Registry) GetCategoryNames(ids []int) []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(ids))
	for _, id := range ids {
		if cat, ok := r.categories[id]; ok {
			names = append(names, cat.Name)
		}
	}
	return names
}

// GetGroup returns a group by ID.
func (r *Registry) GetGroup(id int) *Group {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return r.groups[id]
}

// GetGroupName returns the name of a group by ID.
func (r *Registry) GetGroupName(id int) string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if grp, ok := r.groups[id]; ok {
		return grp.Name
	}
	return ""
}

// AllCategories returns all categories.
func (r *Registry) AllCategories() Categories {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(Categories)
	for k, v := range r.categories {
		result[k] = v
	}
	return result
}

// AllGroups returns all groups.
func (r *Registry) AllGroups() Groups {
	r.mu.RLock()
	defer r.mu.RUnlock()

	result := make(Groups)
	for k, v := range r.groups {
		result[k] = v
	}
	return result
}

// SetCategories sets the categories directly.
func (r *Registry) SetCategories(cats Categories) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.categories = cats
}

// SetGroups sets the groups directly.
func (r *Registry) SetGroups(groups Groups) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.groups = groups
}
