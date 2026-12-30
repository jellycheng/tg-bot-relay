package repository

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/migration"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"
)

func TestTgBotRepositoryEncryptsBotToken(t *testing.T) {
	_, file, _, ok := runtime.Caller(0)
	if !ok {
		t.Fatal("runtime caller")
	}
	root := filepath.Clean(filepath.Join(filepath.Dir(file), "../.."))
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.Load(filepath.Join(root, "configs/config.dev.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	pool := cfg.Database.PoolConfig()
	pool.LogSQL = false
	if err := db.Init(pool); err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	if err := migration.Up(db.SQLDB()); err != nil {
		t.Fatal(err)
	}

	secretToken := fmt.Sprintf("test-secret-%d", time.Now().UnixNano())
	plainToken := "123456:plain-bot-token"
	repo := NewTgBotRepository(cfg.Crypto.Secret)
	bot := &model.TgBot{
		SecretToken: secretToken,
		Name:        "demo bot",
		BotToken:    plainToken,
		RelayURL:    "http://127.0.0.1:19090/hook",
		Remark:      "demo remark",
		Status:      model.TgBotStatusEnabled,
	}
	if err := repo.Create(context.Background(), bot); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.SQLDB().Exec("DELETE FROM tg_bot WHERE id = ?", bot.ID)
	}()

	var stored string
	if err := db.SQLDB().QueryRow("SELECT bot_token FROM tg_bot WHERE id = ?", bot.ID).Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if stored == "" || stored == plainToken {
		t.Fatalf("bot token should be stored encrypted, got %q", stored)
	}

	got, err := repo.GetBySecretToken(context.Background(), secretToken)
	if err != nil {
		t.Fatal(err)
	}
	if got == nil {
		t.Fatal("expected bot row")
	}
	if got.BotToken != plainToken {
		t.Fatalf("decrypted bot token = %q", got.BotToken)
	}
	if got.RelayURL != bot.RelayURL || got.Name != "demo bot" || got.Remark != "demo remark" || !got.IsEnabled() {
		t.Fatalf("unexpected bot: %+v", got)
	}
}
