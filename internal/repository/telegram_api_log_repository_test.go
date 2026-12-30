package repository

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/migration"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"
)

func TestTelegramAPILogRepositoryCreate(t *testing.T) {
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

	repo := NewTelegramAPILogRepository()
	item := &model.TelegramAPILog{
		BotID:          9,
		APIMethod:      "setWebhook",
		RequestParams:  `{"secret_token":"***","url":"https://bot.yourdomain.com/tgwebhook/telegram9"}`,
		ResponseResult: `{"ok":true,"result":true}`,
		Success:        model.TelegramAPILogSuccess,
	}
	if err := repo.Create(context.Background(), item); err != nil {
		t.Fatal(err)
	}
	defer func() {
		_, _ = db.SQLDB().Exec("DELETE FROM telegram_api_log WHERE id = ?", item.ID)
	}()

	var method, requestParams, responseResult string
	var success int8
	if err := db.SQLDB().QueryRow(
		"SELECT api_method, request_params, response_result, success FROM telegram_api_log WHERE id = ?",
		item.ID,
	).Scan(&method, &requestParams, &responseResult, &success); err != nil {
		t.Fatal(err)
	}
	if method != "setWebhook" || requestParams != item.RequestParams || responseResult != item.ResponseResult || success != model.TelegramAPILogSuccess {
		t.Fatalf("stored log mismatch: %s %s %s %d", method, requestParams, responseResult, success)
	}
}
