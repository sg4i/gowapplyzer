package fingerprint

import "testing"

func TestExtractVersion(t *testing.T) {
	got := ExtractVersion("\1", []string{"full", "1.0"})
	if got != "1.0" {
		t.Errorf("got %q, want 1.0", got)
	}
}

func TestFormatAppVersion(t *testing.T) {
	if FormatAppVersion("App", "1.0") != "App:1.0" {
		t.Error("expected App:1.0")
	}
}
