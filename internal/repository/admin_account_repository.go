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

// AdminAccountListFilter 管理端账号列表筛选条件。空值表示不筛选。
type AdminAccountListFilter struct {
	Name             string
	Username         string
	Status           *int8
	IsSuperAdmin     *int8
	StartTime        *time.Time
	EndTime          *time.Time
	UpdatedStartTime *time.Time
	UpdatedEndTime   *time.Time
}

const adminAccountTable = "admin_account"

// AdminAccountRepository 管理端账号数据访问。
type AdminAccountRepository struct{}

func NewAdminAccountRepository() *AdminAccountRepository {
	return &AdminAccountRepository{}
}

func (r *AdminAccountRepository) session() (*dbr.Session, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}
	return sess, nil
}

func (r *AdminAccountRepository) GetByID(ctx context.Context, id uint64) (*model.AdminAccount, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	var account model.AdminAccount
	err = sess.Select("*").From(adminAccountTable).Where("id = ?", id).LoadOneContext(ctx, &account)
	if errors.Is(err, dbr.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *AdminAccountRepository) GetByUsername(ctx context.Context, username string) (*model.AdminAccount, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	var account model.AdminAccount
	err = sess.Select("*").From(adminAccountTable).Where("username = ?", username).LoadOneContext(ctx, &account)
	if errors.Is(err, dbr.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *AdminAccountRepository) GetSuperAdmin(ctx context.Context) (*model.AdminAccount, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	var account model.AdminAccount
	err = sess.Select("*").From(adminAccountTable).
		Where("is_super_admin = ?", model.AdminAccountSuperAdmin).
		OrderBy("id ASC").
		Limit(1).
		LoadOneContext(ctx, &account)
	if errors.Is(err, dbr.ErrNotFound) || errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &account, nil
}

func (r *AdminAccountRepository) List(ctx context.Context, filter AdminAccountListFilter, offset, limit int) ([]model.AdminAccount, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	accounts := make([]model.AdminAccount, 0)
	stmt := applyAdminAccountFilter(sess.Select("*").From(adminAccountTable), filter)
	_, err = stmt.
		OrderBy("id ASC").
		Offset(uint64(offset)).
		Limit(uint64(limit)).
		LoadContext(ctx, &accounts)
	if err != nil {
		return nil, err
	}
	return accounts, nil
}

func (r *AdminAccountRepository) Count(ctx context.Context, filter AdminAccountListFilter) (int64, error) {
	sess, err := r.session()
	if err != nil {
		return 0, err
	}

	var total int64
	stmt := applyAdminAccountFilter(sess.Select("COUNT(*)").From(adminAccountTable), filter)
	err = stmt.LoadOneContext(ctx, &total)
	if err != nil {
		return 0, err
	}
	return total, nil
}

func applyAdminAccountFilter(stmt *dbr.SelectStmt, filter AdminAccountListFilter) *dbr.SelectStmt {
	if name := strings.TrimSpace(filter.Name); name != "" {
		stmt = stmt.Where("name LIKE ?", "%"+escapeLike(name)+"%")
	}
	if username := strings.TrimSpace(filter.Username); username != "" {
		stmt = stmt.Where("username LIKE ?", "%"+escapeLike(username)+"%")
	}
	if filter.Status != nil {
		stmt = stmt.Where("status = ?", *filter.Status)
	}
	if filter.IsSuperAdmin != nil {
		stmt = stmt.Where("is_super_admin = ?", *filter.IsSuperAdmin)
	}
	if filter.StartTime != nil {
		stmt = stmt.Where("created_at >= ?", *filter.StartTime)
	}
	if filter.EndTime != nil {
		stmt = stmt.Where("created_at <= ?", *filter.EndTime)
	}
	if filter.UpdatedStartTime != nil {
		stmt = stmt.Where("updated_at >= ?", *filter.UpdatedStartTime)
	}
	if filter.UpdatedEndTime != nil {
		stmt = stmt.Where("updated_at <= ?", *filter.UpdatedEndTime)
	}
	return stmt
}

func escapeLike(value string) string {
	value = strings.ReplaceAll(value, `\`, `\\`)
	value = strings.ReplaceAll(value, `%`, `\%`)
	value = strings.ReplaceAll(value, `_`, `\_`)
	return value
}

func (r *AdminAccountRepository) Create(ctx context.Context, account *model.AdminAccount) error {
	sess, err := r.session()
	if err != nil {
		return err
	}

	result, err := sess.InsertInto(adminAccountTable).
		Columns("username", "password", "name", "status", "is_super_admin").
		Record(account).
		ExecContext(ctx)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	account.ID = uint64(id)
	return nil
}

func (r *AdminAccountRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(adminAccountTable).Set("status", status).Where("id = ?", id).ExecContext(ctx)
	return err
}

func (r *AdminAccountRepository) UpdatePassword(ctx context.Context, id uint64, passwordHash string) error {
	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(adminAccountTable).Set("password", passwordHash).Where("id = ?", id).ExecContext(ctx)
	return err
}

func (r *AdminAccountRepository) UpdateName(ctx context.Context, id uint64, name string) error {
	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(adminAccountTable).Set("name", name).Where("id = ?", id).ExecContext(ctx)
	return err
}
