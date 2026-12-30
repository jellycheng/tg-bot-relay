package repository

import (
	"context"
	"fmt"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"

	"github.com/gocraft/dbr/v2"
)

const telegramAPILogTable = "telegram_api_log"

// TelegramAPILogRepository Telegram API 调用日志数据访问。
type TelegramAPILogRepository struct{}

func NewTelegramAPILogRepository() *TelegramAPILogRepository {
	return &TelegramAPILogRepository{}
}

func (r *TelegramAPILogRepository) session() (*dbr.Session, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}
	return sess, nil
}

func (r *TelegramAPILogRepository) Create(ctx context.Context, item *model.TelegramAPILog) error {
	if item == nil {
		return fmt.Errorf("telegram api log is nil")
	}

	sess, err := r.session()
	if err != nil {
		return err
	}

	success := item.Success
	if success != model.TelegramAPILogSuccess {
		success = model.TelegramAPILogFailed
	}

	result, err := sess.InsertInto(telegramAPILogTable).
		Columns("bot_id", "api_method", "request_params", "response_result", "success", "error_message").
		Values(
			item.BotID,
			strings.TrimSpace(item.APIMethod),
			item.RequestParams,
			item.ResponseResult,
			success,
			item.ErrorMessage,
		).
		ExecContext(ctx)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	item.ID = uint64(id)
	item.Success = success
	return nil
}
