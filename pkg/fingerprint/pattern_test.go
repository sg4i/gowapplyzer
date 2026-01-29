package fingerprint

import "testing"

func TestLimitQuantifiers(t *testing.T) {
	result := limitQuantifiers("a+")
	if result != "a{1,250}" {
		t.Errorf("got %q, want a{1,250}", result)
	}
}

func TestParseConfidence(t *testing.T) {
	if parseConfidence("50") != 50 {
		t.Error("expected 50")
	}
	if parseConfidence("100") != 100 {
		t.Error("expected 100")
	}
}
