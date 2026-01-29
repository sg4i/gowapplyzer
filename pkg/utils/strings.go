// Package utils provides utility functions.
package utils

import (
	"strings"
	"unsafe"
)

// UnsafeToString converts a byte slice to string without allocation.
func UnsafeToString(data []byte) string {
	if len(data) == 0 {
		return ""
	}
	return *(*string)(unsafe.Pointer(&data))
}

// NormalizeHeader normalizes an HTTP header name to lowercase.
func NormalizeHeader(header string) string {
	return strings.ToLower(header)
}

// NormalizeHeaders normalizes all header names to lowercase.
func NormalizeHeaders(headers map[string][]string) map[string]string {
	result := make(map[string]string, len(headers))
	for key, values := range headers {
		if len(values) > 0 {
			result[strings.ToLower(key)] = strings.ToLower(strings.Join(values, ", "))
		}
	}
	return result
}

// JoinHeaderValues joins multiple header values with ", ".
func JoinHeaderValues(values []string) string {
	if len(values) == 0 {
		return ""
	}
	if len(values) == 1 {
		return values[0]
	}
	return strings.Join(values, ", ")
}

// ParseCookies parses cookie strings into name-value pairs.
func ParseCookies(cookies []string) map[string]string {
	result := make(map[string]string)
	for _, cookie := range cookies {
		parts := strings.SplitN(strings.TrimSpace(cookie), "=", 2)
		if len(parts) == 2 {
			result[parts[0]] = parts[1]
		} else if len(parts) == 1 && parts[0] != "" {
			result[parts[0]] = ""
		}
	}
	return result
}

// SplitSetCookie splits a Set-Cookie header value into individual cookies.
func SplitSetCookie(header string) []string {
	var cookies []string
	for _, part := range strings.Split(header, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		if strings.Contains(part, ";") {
			subparts := strings.Split(part, ";")
			for _, sp := range subparts {
				sp = strings.TrimSpace(sp)
				if sp != "" && strings.Contains(sp, "=") {
					cookies = append(cookies, sp)
				}
			}
		} else if strings.Contains(part, "=") {
			cookies = append(cookies, part)
		}
	}
	return cookies
}

// ToLowerBytes converts bytes to lowercase.
func ToLowerBytes(data []byte) []byte {
	result := make([]byte, len(data))
	for i, b := range data {
		if b >= 'A' && b <= 'Z' {
			result[i] = b + 32
		} else {
			result[i] = b
		}
	}
	return result
}
