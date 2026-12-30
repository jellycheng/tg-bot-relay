package repository

import (
	"context"
	"fmt"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"

	"github.com/gocraft/dbr/v2"
)

const illegalRequestLogTable = "illegal_request_log"

// IllegalRequestLogRepository 非法请求记录数据访问。
type IllegalRequestLogRepository struct{}

func NewIllegalRequestLogRepository() *IllegalRequestLogRepository {
	return &IllegalRequestLogRepository{}
}

func (r *IllegalRequestLogRepository) session() (*dbr.Session, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}
	return sess, nil
}

func (r *IllegalRequestLogRepository) Create(ctx context.Context, item *model.IllegalRequestLog) error {
	if item == nil {
		return fmt.Errorf("illegal request log is nil")
	}

	sess, err := r.session()
	if err != nil {
		return err
	}

	result, err := sess.InsertInto(illegalRequestLogTable).
		Columns("url", "method", "body").
		Values(strings.TrimSpace(item.URL), strings.TrimSpace(item.Method), item.Body).
		ExecContext(ctx)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	item.ID = uint64(id)
	return nil
}