package avassaapi

import "strings"

// TrimString returns a pointer to a trimmed string, or nil if the input is nil.
func TrimString(s *string) *string {
	if s == nil {
		return nil
	}
	trimmed := strings.TrimSpace(*s)
	return &trimmed
}

// TrimStringValue trims a string value and returns the trimmed result.
func TrimStringValue(s string) string {
	return strings.TrimSpace(s)
}

// TrimStringSlice trims all strings in a slice and returns a new slice.
func TrimStringSlice(s []string) []string {
	if s == nil {
		return nil
	}
	result := make([]string, len(s))
	for i, v := range s {
		result[i] = strings.TrimSpace(v)
	}
	return result
}

// TrimStringMap trims all values in a string map and returns a new map.
func TrimStringMap(m map[string]string) map[string]string {
	if m == nil {
		return nil
	}
	result := make(map[string]string, len(m))
	for k, v := range m {
		result[k] = strings.TrimSpace(v)
	}
	return result
}

// TrimStringPtrMap trims all string pointer values in a map and returns a new map.
func TrimStringPtrMap(m map[string]*string) map[string]*string {
	if m == nil {
		return nil
	}
	result := make(map[string]*string, len(m))
	for k, v := range m {
		result[k] = TrimString(v)
	}
	return result
}
