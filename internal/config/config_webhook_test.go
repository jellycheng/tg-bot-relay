package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestTelegramWebhookURL(t *testing.T) {
	cfg := &Config{Telegram: TelegramConfig{
		WebhookURL: "https://bot.yourdomain.com",
	}}
	got, err := cfg.TelegramWebhookURL(1)
	if err != nil {
		t.Fatal(err)
	}
	want := "https://bot.yourdomain.com/tgwebhook/telegram1"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}

	trailing := &Config{Telegram: TelegramConfig{
		WebhookURL: "https://bot.yourdomain.com/",
	}}
	got, err = trailing.TelegramWebhookURL(1)
	if err != nil {
		t.Fatal(err)
	}
	if got != want {
		t.Fatalf("trailing slash: got %q, want %q", got, want)
	}
}

func TestTelegramWebhookURLRejectsBadBase(t *testing.T) {
	cfg := &Config{}
	if _, err := cfg.TelegramWebhookURL(1); err == nil {
		t.Fatal("expected error for empty base url")
	}

	cfg.Telegram.WebhookURL = "ftp://bot.yourdomain.com"
	if _, err := cfg.TelegramWebhookURL(1); err == nil {
		t.Fatal("expected error for non-http url")
	}
}

func TestLoadTelegramWebhookURLEnvOverride(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	content := []byte("telegram:\n  webhook_url: \"https://bot.yourdomain.com\"\n")
	if err := os.WriteFile(path, content, 0o644); err != nil {
		t.Fatal(err)
	}

	t.Setenv("TELEGRAM_WEBHOOK_URL", "https://example.com")
	cfg, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	got, err := cfg.TelegramWebhookURL(7)
	if err != nil {
		t.Fatal(err)
	}
	if got != "https://example.com/tgwebhook/telegram7" {
		t.Fatalf("got %q", got)
	}
}