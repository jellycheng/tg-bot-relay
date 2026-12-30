package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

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

func (r *MessageRepository) GetByBatchNo(ctx context.Context, batchNo string) (*model.Message, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}

	var message model.Message
	err := sess.Select("*").From(messageTable).Where("batch_no = ? AND status = 1", batchNo).LoadOneContext(ctx, &message)
	if errors.Is(err, dbr.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &message, nil
}
