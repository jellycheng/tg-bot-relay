package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/pkg/utils"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrAppParam    = errors.New("invalid app params")
	ErrAppNotFound = errors.New("app not found")
)

// AppListResult 管理端应用列表。
type AppListResult struct {
	List     []model.App
	Total    int64
	Page     int
	PageSize int
}

// AppService 外部接入应用业务。
type AppService struct {
	repo *repository.AppRepository
}

func NewAppService(cfg *config.Config) *AppService {
	secret := ""
	if cfg != nil {
		secret = cfg.Crypto.Secret
	}
	return &AppService{repo: repository.NewAppRepository(secret)}
}

func (s *AppService) Create(ctx context.Context, appName string) (*model.App, error) {
	appName = strings.TrimSpace(appName)
	if err := validateAppName(appName); err != nil {
		return nil, err
	}

	const maxRetries = 3
	var lastErr error
	for i := 0; i < maxRetries; i++ {
		appID, err := utils.UUID()
		if err != nil {
			return nil, err
		}
		appSecret, err := utils.RandomHex(32)
		if err != nil {
			return nil, err
		}
		app := &model.App{
			AppName:   appName,
			AppID:     appID,
			AppSecret: appSecret,
			Status:    model.AppStatusEnabled,
		}
		if err := s.repo.Create(ctx, app); err != nil {
			if isAppDuplicateKey(err) {
				lastErr = err
				continue
			}
			return nil, err
		}
		return s.repo.GetByID(ctx, app.ID)
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("%w: generate app_id failed", ErrAppParam)
}

func (s *AppService) UpdateAppName(ctx context.Context, id uint64, appName string) (*model.App, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrAppParam)
	}
	appName = strings.TrimSpace(appName)
	if err := validateAppName(appName); err != nil {
		return nil, err
	}
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrAppNotFound
	}
	if err := s.repo.UpdateAppName(ctx, id, appName); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *AppService) GetDetail(ctx context.Context, id uint64) (*model.App, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrAppParam)
	}
	app, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if app == nil {
		return nil, ErrAppNotFound
	}
	return app, nil
}

func (s *AppService) ListSimple(ctx context.Context) ([]model.AppSimpleItem, error) {
	return s.repo.ListSimple(ctx)
}

func (s *AppService) List(ctx context.Context, filter repository.AppListFilter, page, pageSize int) (*AppListResult, error) {
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	total, err := s.repo.Count(ctx, filter)
	if err != nil {
		return nil, err
	}
	list, err := s.repo.List(ctx, filter, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	return &AppListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

func (s *AppService) SetStatus(ctx context.Context, id uint64, status int8) (*model.App, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrAppParam)
	}
	if status != model.AppStatusDisabled && status != model.AppStatusEnabled {
		return nil, fmt.Errorf("%w: invalid status", ErrAppParam)
	}
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrAppNotFound
	}
	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func validateAppName(appName string) error {
	if utf8.RuneCountInString(appName) > 128 {
		return fmt.Errorf("%w: app_name is too long", ErrAppParam)
	}
	return nil
}

func isAppDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}