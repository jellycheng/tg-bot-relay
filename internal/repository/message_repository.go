package repository

import (
	"context"
	"fmt"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"

	"github.com/gocraft/dbr/v2"
)

const messageTable = "message"

// MessageRepository 消息数据访问。
type MessageRepository struct{}

func NewMessageRepository() *MessageRepository {
	return &MessageRepository{}
}

func (r *MessageRepository) session() (*dbr.Session, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}
	return sess, nil
}

func (r *MessageRepository) Create(ctx context.Context, item *model.Message) error {
	if item == nil {
		return fmt.Errorf("message is nil")
	}
	if item.BotID == 0 {
		return fmt.Errorf("bot_id is required")
	}

	sess, err := r.session()
	if err != nil {
		return err
	}

	relayStatus := item.RelayStatus
	if relayStatus != model.MessageRelayStatusPending &&
		relayStatus != model.MessageRelayStatusSuccess &&
		relayStatus != model.MessageRelayStatusFailed {
		relayStatus = model.MessageRelayStatusPending
	}
	relayFailCount := item.RelayFailCount
	if relayFailCount < 0 {
		relayFailCount = 0
	}

	result, err := sess.InsertInto(messageTable).
		Columns("bot_id", "url", "method", "body", "relay_url", "relay_status", "relay_fail_count").
		Values(
			item.BotID,
			strings.TrimSpace(item.URL),
			strings.TrimSpace(item.Method),
			item.Body,
			strings.TrimSpace(item.RelayURL),
			relayStatus,
			relayFailCount,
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
	item.RelayStatus = relayStatus
	item.RelayFailCount = relayFailCount
	return nil
}