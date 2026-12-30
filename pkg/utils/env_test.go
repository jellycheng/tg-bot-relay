package utils

import "testing"

func TestGetenv(t *testing.T) {
	const key = "TG_BOT_RELAY_TEST_GETENV"

	t.Setenv(key, "")
	if got := Getenv(key, "fallback"); got != "fallback" {
		t.Fatalf("empty value: got %q", got)
	}

	t.Setenv(key, "  demo  ")
	if got := Getenv(key, "fallback"); got != "demo" {
		t.Fatalf("trimmed value: got %q", got)
	}
}
