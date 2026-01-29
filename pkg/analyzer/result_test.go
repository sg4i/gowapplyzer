package analyzer

import "testing"

func TestNewUniqueResults(t *testing.T) {
	ur := NewUniqueResults()
	ur.Add("test", "1.0", 80)
	if !ur.Has("test") {
		t.Error("expected Has to return true")
	}
}
