package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/pkg/db"
	"tg-bot-relay/pkg/utils"

	"github.com/gocraft/dbr/v2"
)

const appTable = "app"

// AppRepository 外部接入应用数据访问。app_secret 入库前加密，读出后解密。
type AppRepository struct {
	secret string
}

func NewAppRepository(secret string) *AppRepository {
	return &AppRepository{secret: secret}
}

func (r *AppRepository) session() (*dbr.Session, error) {
	sess := db.Session()
	if sess == nil {
		return nil, fmt.Errorf("database is nil")
	}
	return sess, nil
}

func (r *AppRepository) Create(ctx context.Context, app *model.App) error {
	if app == nil {
		return fmt.Errorf("app is nil")
	}
	appID := strings.TrimSpace(app.AppID)
	appSecret := strings.TrimSpace(app.AppSecret)
	if appID == "" {
		return fmt.Errorf("app_id is required")
	}
	if appSecret == "" {
		return fmt.Errorf("app_secret is required")
	}

	encrypted, err := utils.Encrypt(appSecret, r.secret)
	if err != nil {
		return fmt.Errorf("encrypt app secret: %w", err)
	}

	sess, err := r.session()
	if err != nil {
		return err
	}

	status := app.Status
	if status != model.AppStatusDisabled && status != model.AppStatusEnabled {
		status = model.AppStatusEnabled
	}

	result, err := sess.InsertInto(appTable).
		Columns("app_name", "app_id", "app_secret", "status").
		Values(strings.TrimSpace(app.AppName), appID, encrypted, status).
		ExecContext(ctx)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	app.ID = uint64(id)
	app.AppName = strings.TrimSpace(app.AppName)
	app.AppID = appID
	app.AppSecret = appSecret
	app.Status = status
	return nil
}

func (r *AppRepository) GetByID(ctx context.Context, id uint64) (*model.App, error) {
	if id == 0 {
		return nil, nil
	}
	return r.getOne(ctx, "id = ?", id)
}

const appSimpleListMax = 500

func (r *AppRepository) ListSimple(ctx context.Context) ([]model.AppSimpleItem, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	items := make([]model.AppSimpleItem, 0)
	_, err = sess.Select("app_id", "app_name", "status").
		From(appTable).
		OrderBy("id DESC").
		Limit(appSimpleListMax).
		LoadContext(ctx, &items)
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (r *AppRepository) GetByAppID(ctx context.Context, appID string) (*model.App, error) {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil, nil
	}
	return r.getOne(ctx, "app_id = ?", appID)
}

// AppListFilter 应用列表筛选。空值表示不筛选。
type AppListFilter struct {
	ID      uint64
	AppName string
	AppID   string
	Status  *int8
}

func (r *AppRepository) List(ctx context.Context, filter AppListFilter, offset, limit int) ([]model.App, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	apps := make([]model.App, 0)
	stmt := applyAppFilter(sess.Select("*").From(appTable), filter)
	_, err = stmt.OrderBy("id DESC").Offset(uint64(offset)).Limit(uint64(limit)).LoadContext(ctx, &apps)
	if err != nil {
		return nil, err
	}
	for i := range apps {
		if err := r.decryptApp(&apps[i]); err != nil {
			return nil, err
		}
	}
	return apps, nil
}

func (r *AppRepository) Count(ctx context.Context, filter AppListFilter) (int64, error) {
	sess, err := r.session()
	if err != nil {
		return 0, err
	}

	var total int64
	stmt := applyAppFilter(sess.Select("COUNT(*)").From(appTable), filter)
	if err := stmt.LoadOneContext(ctx, &total); err != nil {
		return 0, err
	}
	return total, nil
}

func applyAppFilter(stmt *dbr.SelectStmt, filter AppListFilter) *dbr.SelectStmt {
	if filter.ID > 0 {
		stmt = stmt.Where("id = ?", filter.ID)
	}
	if name := strings.TrimSpace(filter.AppName); name != "" {
		stmt = stmt.Where("app_name LIKE ?", "%"+escapeLike(name)+"%")
	}
	if appID := strings.TrimSpace(filter.AppID); appID != "" {
		stmt = stmt.Where("app_id = ?", appID)
	}
	if filter.Status != nil {
		stmt = stmt.Where("status = ?", *filter.Status)
	}
	return stmt
}

func (r *AppRepository) UpdateAppName(ctx context.Context, id uint64, appName string) error {
	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(appTable).
		Set("app_name", strings.TrimSpace(appName)).
		Where("id = ?", id).
		ExecContext(ctx)
	return err
}

func (r *AppRepository) UpdateStatus(ctx context.Context, id uint64, status int8) error {
	sess, err := r.session()
	if err != nil {
		return err
	}
	_, err = sess.Update(appTable).
		Set("status", status).
		Where("id = ?", id).
		ExecContext(ctx)
	return err
}

func (r *AppRepository) getOne(ctx context.Context, where string, arg any) (*model.App, error) {
	sess, err := r.session()
	if err != nil {
		return nil, err
	}

	var app model.App
	err = sess.Select("*").From(appTable).Where(where, arg).LoadOneContext(ctx, &app)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	if err := r.decryptApp(&app); err != nil {
		return nil, err
	}
	return &app, nil
}

func (r *AppRepository) decryptApp(app *model.App) error {
	plain, err := utils.Decrypt(app.AppSecret, r.secret)
	if err != nil {
		return fmt.Errorf("decrypt app secret: %w", err)
	}
	app.AppSecret = plain
	return nil
}