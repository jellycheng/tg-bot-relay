package repository

import (
	"context"
	"fmt"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"
	"tg-bot-relay/pkg/utils"

	"github.com/gocraft/dbr/v2"
)

const adminLoginTokenTable = "admin_login_token"

// AdminLoginTokenRepository 管理端登录 token 数据访问。token 入库前加密，比对时解密。
type AdminLoginTokenRepository struct {
	secret string
}

func NewAdminLoginTokenRepository(secret string) *AdminLoginTokenRepository {
	return &AdminLoginTokenRepository{secret: secret}
}

func (r *AdminLoginTokenRepository) session() (*dbr.Session, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}
	return sess, nil
}

func (r *AdminLoginTokenRepository) Create(ctx context.Context, item *model.AdminLoginToken) error {
	if item == nil {
		return fmt.Errorf("login token is nil")
	}
	plain := strings.TrimSpace(item.Token)
	if plain == "" {
		return fmt.Errorf("login token is required")
	}
	encrypted, err := utils.Encrypt(plain, r.secret)
	if err != nil {
		return fmt.Errorf("encrypt login token: %w", err)
	}

	sess, err := r.session()
	if err != nil {
		return err
	}

	stored := *item
	stored.Token = encrypted
	result, err := sess.InsertInto(adminLoginTokenTable).
		Columns("admin_id", "token", "expires_at", "status").
		Record(&stored).
		ExecContext(ctx)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	item.ID = uint64(id)
	item.Token = plain
	return nil
}

func (r *AdminLoginTokenRepository) GetByToken(ctx context.Context, token string) (*model.AdminLoginToken, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, nil
	}
	return r.findByPlainToken(ctx, token)
}

func (r *AdminLoginTokenRepository) InvalidateByToken(ctx context.Context, token string) error {
	item, err := r.GetByToken(ctx, token)
	if err != nil {
		return err
	}
	if item == nil {
		return nil
	}

	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(adminLoginTokenTable).
		Set("status", model.AdminLoginTokenStatusInvalid).
		Where("id = ?", item.ID).
		ExecContext(ctx)
	return err
}

// InvalidateByAdminIDExceptToken 使指定管理员除 keepPlainToken 外的有效 token 失效。
func (r *AdminLoginTokenRepository) InvalidateByAdminIDExceptToken(ctx context.Context, adminID uint64, keepPlainToken string) error {
	keepPlainToken = strings.TrimSpace(keepPlainToken)
	sess, err := r.session()
	if err != nil {
		return err
	}

	var items []model.AdminLoginToken
	_, err = sess.Select("*").From(adminLoginTokenTable).
		Where("admin_id = ? AND status = ?", adminID, model.AdminLoginTokenStatusValid).
		LoadContext(ctx, &items)
	if err != nil {
		return err
	}

	for i := range items {
		plain, err := utils.Decrypt(items[i].Token, r.secret)
		if err != nil {
			continue
		}
		if keepPlainToken != "" && plain == keepPlainToken {
			continue
		}
		if _, err := sess.Update(adminLoginTokenTable).
			Set("status", model.AdminLoginTokenStatusInvalid).
			Where("id = ?", items[i].ID).
			ExecContext(ctx); err != nil {
			return err
		}
	}
	return nil
}

func (r *AdminLoginTokenRepository) InvalidateByAdminID(ctx context.Context, adminID uint64) error {
	sess, err := r.session()
	if err != nil {
		return err
	}

	_, err = sess.Update(adminLoginTokenTable).
		Set("status", model.AdminLoginTokenStatusInvalid).
		Where("admin_id = ? AND status = ?", adminID, model.AdminLoginTokenStatusValid).
		ExecContext(ctx)
	return err
}

func (r *AdminLoginTokenRepository) findByPlainToken(ctx context.Context, token string) (*model.AdminLoginToken, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	var items []model.AdminLoginToken
	if _, err := sess.Select("*").From(adminLoginTokenTable).LoadContext(ctx, &items); err != nil {
		return nil, err
	}
	for i := range items {
		plain, err := utils.Decrypt(items[i].Token, r.secret)
		if err != nil {
			continue
		}
		if plain == token {
			items[i].Token = plain
			return &items[i], nil
		}
	}
	return nil, nil
}
