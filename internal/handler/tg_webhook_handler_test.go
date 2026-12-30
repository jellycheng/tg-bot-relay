package handler

import (
	"testing"
)

func TestSecretTokenMatches(t *testing.T) {
	if !secretTokenMatches("abc", "abc") {
		t.Fatal("expected match")
	}
	if secretTokenMatches("abc", "abd") {
		t.Fatal("expected mismatch")
	}
	if secretTokenMatches("abc", "ab") {
		t.Fatal("expected length mismatch")
	}
	if secretTokenMatches("", "x") {
		t.Fatal("expected empty expected to fail")
	}
}

func TestParseTelegramWebhookID(t *testing.T) {
	id, ok := parseTelegramWebhookID("telegram9")
	if !ok || id != 9 {
		t.Fatalf("telegram9 => %d %v", id, ok)
	}
	id, ok = parseTelegramWebhookID("telegram01")
	if !ok || id != 1 {
		t.Fatalf("telegram01 => %d %v", id, ok)
	}
	for _, name := range []string{"telegram", "telegram0", "bot9", "telegram9a", ""} {
		if _, ok := parseTelegramWebhookID(name); ok {
			t.Fatalf("expected reject %q", name)
		}
	}
}
