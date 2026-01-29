// Package fingerprint provides data structures for technology fingerprints.
package fingerprint

import (
	"encoding/json"
)

// Technology represents a raw technology fingerprint from JSON.
type Technology struct {
	Name        string   `json:"-"`
	Cats        []int    `json:"cats"`
	Website     string   `json:"website"`
	Description string   `json:"description,omitempty"`
	Icon        string   `json:"icon,omitempty"`
	CPE         string   `json:"cpe,omitempty"`
	OSS         bool     `json:"oss,omitempty"`
	SAAS        bool     `json:"saas,omitempty"`
	Pricing     []string `json:"pricing,omitempty"`

	// Detection patterns
	Cookies    map[string]string      `json:"cookies,omitempty"`
	Headers    map[string]string      `json:"headers,omitempty"`
	HTML       StringOrArray          `json:"html,omitempty"`
	Scripts    StringOrArray          `json:"scripts,omitempty"`
	ScriptSrc  StringOrArray          `json:"scriptSrc,omitempty"`
	Meta       map[string]interface{} `json:"meta,omitempty"`
	JS         map[string]string      `json:"js,omitempty"`
	DOM        interface{}            `json:"dom,omitempty"`
	URL        StringOrArray          `json:"url,omitempty"`
	CSS        StringOrArray          `json:"css,omitempty"`
	Robots     StringOrArray          `json:"robots,omitempty"`
	CertIssuer string                 `json:"certIssuer,omitempty"`
	DNS        map[string]string      `json:"dns,omitempty"`
	Text       StringOrArray          `json:"text,omitempty"`
	Xhr        StringOrArray          `json:"xhr,omitempty"`
	Probe      map[string]string      `json:"probe,omitempty"`

	// Dependencies
	Implies     StringOrArray `json:"implies,omitempty"`
	Excludes    StringOrArray `json:"excludes,omitempty"`
	Requires    StringOrArray `json:"requires,omitempty"`
	RequiresCat []int         `json:"requiresCategory,omitempty"`
}

// StringOrArray is a type that can unmarshal from either a string or an array of strings.
type StringOrArray []string

// UnmarshalJSON implements json.Unmarshaler for StringOrArray.
func (s *StringOrArray) UnmarshalJSON(data []byte) error {
	// Try to unmarshal as a single string first
	var single string
	if err := json.Unmarshal(data, &single); err == nil {
		*s = []string{single}
		return nil
	}

	// Try to unmarshal as an array of strings
	var arr []string
	if err := json.Unmarshal(data, &arr); err != nil {
		return err
	}
	*s = arr
	return nil
}

// MarshalJSON implements json.Marshaler for StringOrArray.
func (s StringOrArray) MarshalJSON() ([]byte, error) {
	if len(s) == 1 {
		return json.Marshal(s[0])
	}
	return json.Marshal([]string(s))
}

// Technologies is a map of technology name to Technology.
type Technologies map[string]*Technology

// UnmarshalJSON implements json.Unmarshaler for Technologies.
func (t *Technologies) UnmarshalJSON(data []byte) error {
	// Unmarshal into a map first
	var raw map[string]*Technology
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}

	// Set the name field for each technology
	for name, tech := range raw {
		tech.Name = name
	}

	*t = raw
	return nil
}

// FingerprintsData represents the root structure of the fingerprints JSON.
type FingerprintsData struct {
	Technologies Technologies `json:"technologies"`
}

// MetaPatterns handles the meta tag patterns which can be string or array.
type MetaPatterns map[string]StringOrArray

// UnmarshalMetaPatterns converts the raw meta map to normalized MetaPatterns.
func UnmarshalMetaPatterns(raw map[string]interface{}) MetaPatterns {
	result := make(MetaPatterns)
	for key, val := range raw {
		switch v := val.(type) {
		case string:
			result[key] = StringOrArray{v}
		case []interface{}:
			arr := make([]string, 0, len(v))
			for _, item := range v {
				if s, ok := item.(string); ok {
					arr = append(arr, s)
				}
			}
			result[key] = arr
		}
	}
	return result
}

// DOMPatterns represents DOM selector patterns which can have various structures.
type DOMPatterns struct {
	Selectors  []string
	Attributes map[string]map[string]string
}

// UnmarshalDOMPatterns converts the raw DOM field to normalized DOMPatterns.
func UnmarshalDOMPatterns(raw interface{}) *DOMPatterns {
	result := &DOMPatterns{
		Selectors:  make([]string, 0),
		Attributes: make(map[string]map[string]string),
	}

	switch v := raw.(type) {
	case string:
		result.Selectors = append(result.Selectors, v)
	case []interface{}:
		for _, item := range v {
			if s, ok := item.(string); ok {
				result.Selectors = append(result.Selectors, s)
			}
		}
	case map[string]interface{}:
		for selector, attrs := range v {
			if attrMap, ok := attrs.(map[string]interface{}); ok {
				result.Attributes[selector] = make(map[string]string)
				for attrKey, attrVal := range attrMap {
					switch av := attrVal.(type) {
					case string:
						result.Attributes[selector][attrKey] = av
					case map[string]interface{}:
						// Handle nested attributes structure
						for k, val := range av {
							if s, ok := val.(string); ok {
								result.Attributes[selector][k] = s
							}
						}
					}
				}
			}
		}
	}

	return result
}
