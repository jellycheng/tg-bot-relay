package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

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
	relayCount := item.RelayCount
	if relayCount < 0 {
		relayCount = 0
	}

	result, err := sess.InsertInto(messageTable).
		Columns("bot_id", "url", "method", "body", "relay_url", "relay_status", "relay_fail_count", "relay_count").
		Values(
			item.BotID,
			strings.TrimSpace(item.URL),
			strings.TrimSpace(item.Method),
			item.Body,
			strings.TrimSpace(item.RelayURL),
			relayStatus,
			relayFailCount,
			relayCount,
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
	item.RelayCount = relayCount
	return nil
}

func (r *MessageRepository) GetByID(ctx context.Context, id uint64) (*model.Message, error) {
	if id == 0 {
		return nil, nil
	}
	sess, err := r.session()
	if err != nil {
		return nil, err
	}
	var item model.Message
	err = sess.Select("*").From(messageTable).Where("id = ?", id).LoadOneContext(ctx, &item)
	if errors.Is(err, dbr.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// MessageListFilter message 列表筛选。零值时间指针表示不按该时间条件筛选。
type MessageListFilter struct {
	BotID            uint64
	RelayStatus      *int8
	CreatedStartTime *time.Time
	CreatedEndTime   *time.Time
	UpdatedStartTime *time.Time
	UpdatedEndTime   *time.Time
}

func (r *MessageRepository) List(ctx context.Context, filter MessageListFilter, offset, limit int) ([]model.Message, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	list := make([]model.Message, 0)
	stmt := applyMessageFilter(sess.Select("*").From(messageTable), filter)
	_, err = stmt.OrderBy("id DESC").Offset(uint64(offset)).Limit(uint64(limit)).LoadContext(ctx, &list)
	if err != nil {
		return nil, err
	}
	return list, nil
}

func (r *MessageRepository) Count(ctx context.Context, filter MessageListFilter) (int64, error) {
	sess, err := r.session()
	if err != nil {
		return 0, err
	}

	var total int64
	stmt := applyMessageFilter(sess.Select("COUNT(*)").From(messageTable), filter)
	if err := stmt.LoadOneContext(ctx, &total); err != nil {
		return 0, err
	}
	return total, nil
}

func applyMessageFilter(stmt *dbr.SelectStmt, filter MessageListFilter) *dbr.SelectStmt {
	if filter.BotID > 0 {
		stmt = stmt.Where("bot_id = ?", filter.BotID)
	}
	if filter.RelayStatus != nil {
		stmt = stmt.Where("relay_status = ?", *filter.RelayStatus)
	}
	if filter.CreatedStartTime != nil {
		stmt = stmt.Where("created_at >= ?", *filter.CreatedStartTime)
	}
	if filter.CreatedEndTime != nil {
		stmt = stmt.Where("created_at <= ?", *filter.CreatedEndTime)
	}
	if filter.UpdatedStartTime != nil {
		stmt = stmt.Where("updated_at >= ?", *filter.UpdatedStartTime)
	}
	if filter.UpdatedEndTime != nil {
		stmt = stmt.Where("updated_at <= ?", *filter.UpdatedEndTime)
	}
	return stmt
}