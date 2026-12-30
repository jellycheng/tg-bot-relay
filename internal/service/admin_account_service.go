package service

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/pkg/redis"
	"tg-bot-relay/pkg/utils"
)

var (
	ErrAdminLoginParam    = errors.New("username and password are required")
	ErrAdminLoginFailed   = errors.New("invalid username or password")
	ErrAdminLoginLocked   = errors.New("account is locked")
	ErrAdminLoginDisabled = errors.New("account is disabled")
	ErrAdminUnauthorized  = errors.New("unauthorized")
)

// AdminAccountListResult 管理端账号列表。
type AdminAccountListResult struct {
	List     []model.AdminAccount
	Total    int64
	Page     int
	PageSize int
}

// AdminLoginResult 管理端登录成功结果。
type AdminLoginResult struct {
	Token     string
	ExpiresAt *time.Time
	Account   *model.AdminAccount
}

// AdminAccountService 管理端账号业务。
type AdminAccountService struct {
	cfg       *config.Config
	repo      *repository.AdminAccountRepository
	tokenRepo *repository.AdminLoginTokenRepository
}

func NewAdminAccountService(cfg *config.Config) *AdminAccountService {
	secret := ""
	if cfg != nil {
		secret = cfg.Crypto.Secret
	}
	return &AdminAccountService{
		cfg:       cfg,
		repo:      repository.NewAdminAccountRepository(),
		tokenRepo: repository.NewAdminLoginTokenRepository(secret),
	}
}

func (s *AdminAccountService) GetByID(ctx context.Context, id uint64) (*model.AdminAccount, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *AdminAccountService) Create(ctx context.Context, username, password, name string) (*model.AdminAccount, error) {
	username = strings.TrimSpace(username)
	name = strings.TrimSpace(name)
	if username == "" || password == "" {
		return nil, fmt.Errorf("username and password are required")
	}

	existed, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if existed != nil {
		return nil, fmt.Errorf("username already exists")
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, err
	}

	account := &model.AdminAccount{
		Username:     username,
		Password:     hash,
		Name:         name,
		Status:       model.AdminAccountStatusEnabled,
		IsSuperAdmin: model.AdminAccountNotSuperAdmin,
	}
	if err := s.repo.Create(ctx, account); err != nil {
		return nil, err
	}
	return account, nil
}

// EnsureSuperAdmin 在超级管理员不存在时，用给定账号和密码创建一条记录。已存在则直接返回。
func (s *AdminAccountService) EnsureSuperAdmin(ctx context.Context, username, password string) (*model.AdminAccount, bool, error) {
	existed, err := s.repo.GetSuperAdmin(ctx)
	if err != nil {
		return nil, false, err
	}
	if existed != nil {
		return existed, false, nil
	}

	username = strings.TrimSpace(username)
	password = strings.TrimSpace(password)
	if username == "" || password == "" {
		return nil, false, fmt.Errorf("super admin username and password are required")
	}
	if len([]rune(username)) > 64 {
		return nil, false, fmt.Errorf("super admin username is too long")
	}

	taken, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, false, err
	}
	if taken != nil {
		return nil, false, fmt.Errorf("username already exists")
	}

	hash, err := utils.HashPassword(password)
	if err != nil {
		return nil, false, err
	}

	account := &model.AdminAccount{
		Username:     username,
		Password:     hash,
		Name:         "超级管理员",
		Status:       model.AdminAccountStatusEnabled,
		IsSuperAdmin: model.AdminAccountSuperAdmin,
	}
	if err := s.repo.Create(ctx, account); err != nil {
		again, getErr := s.repo.GetSuperAdmin(ctx)
		if getErr == nil && again != nil {
			return again, false, nil
		}
		return nil, false, err
	}
	return account, true, nil
}

// Login 校验管理端账号密码，成功后签发登录 token。密码连续错误达到上限后锁定一段时间。
func (s *AdminAccountService) Login(ctx context.Context, username, password string) (*AdminLoginResult, error) {
	username = strings.TrimSpace(username)
	if username == "" || password == "" {
		return nil, ErrAdminLoginParam
	}

	locked, err := s.loginLocked(ctx, username)
	if err != nil {
		return nil, err
	}
	if locked {
		return nil, ErrAdminLoginLocked
	}

	account, err := s.repo.GetByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if account == nil || !utils.CheckPassword(account.Password, password) {
		if lockErr := s.recordLoginFail(ctx, username); lockErr != nil {
			return nil, lockErr
		}
		locked, err = s.loginLocked(ctx, username)
		if err != nil {
			return nil, err
		}
		if locked {
			return nil, ErrAdminLoginLocked
		}
		return nil, ErrAdminLoginFailed
	}
	if !account.IsEnabled() {
		return nil, ErrAdminLoginDisabled
	}

	if err := s.clearLoginFail(ctx, username); err != nil {
		return nil, err
	}

	token, err := utils.UUID()
	if err != nil {
		return nil, err
	}
	item := &model.AdminLoginToken{
		AdminID: account.ID,
		Token:   token,
		Status:  model.AdminLoginTokenStatusValid,
	}
	if err := s.tokenRepo.Create(ctx, item); err != nil {
		return nil, err
	}
	return &AdminLoginResult{Token: token, ExpiresAt: item.ExpiresAt, Account: account}, nil
}

func (s *AdminAccountService) loginLocked(ctx context.Context, username string) (bool, error) {
	if redis.Client() == nil {
		return false, fmt.Errorf("redis not initialized")
	}
	n, err := redis.Exists(ctx, adminLoginLockKey(username))
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *AdminAccountService) recordLoginFail(ctx context.Context, username string) error {
	client := redis.Client()
	if client == nil {
		return fmt.Errorf("redis not initialized")
	}
	key := adminLoginFailKey(username)
	count, err := client.Incr(ctx, key).Result()
	if err != nil {
		return err
	}
	maxFails := 5
	lockSeconds := 600
	if s.cfg != nil {
		if s.cfg.Admin.LoginMaxFails > 0 {
			maxFails = s.cfg.Admin.LoginMaxFails
		}
		if s.cfg.Admin.LoginLockSeconds > 0 {
			lockSeconds = s.cfg.Admin.LoginLockSeconds
		}
	}
	if count < int64(maxFails) {
		return nil
	}
	if err := redis.Set(ctx, adminLoginLockKey(username), "1", time.Duration(lockSeconds)*time.Second); err != nil {
		return err
	}
	return redis.Del(ctx, key)
}

func (s *AdminAccountService) clearLoginFail(ctx context.Context, username string) error {
	if redis.Client() == nil {
		return fmt.Errorf("redis not initialized")
	}
	return redis.Del(ctx, adminLoginFailKey(username), adminLoginLockKey(username))
}

func adminLoginFailKey(username string) string {
	return "admin:login:fail:" + username
}

func adminLoginLockKey(username string) string {
	return "admin:login:lock:" + username
}

// Logout 将当前登录 token 标记为失效。
func (s *AdminAccountService) Logout(ctx context.Context, token string) error {
	token = strings.TrimSpace(token)
	if token == "" {
		return ErrAdminUnauthorized
	}
	return s.tokenRepo.InvalidateByToken(ctx, token)
}

// AuthByToken 校验管理端登录 token，并返回对应的启用账号。
func (s *AdminAccountService) AuthByToken(ctx context.Context, token string) (*model.AdminAccount, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return nil, ErrAdminUnauthorized
	}
	item, err := s.tokenRepo.GetByToken(ctx, token)
	if err != nil {
		return nil, err
	}
	if !item.IsValid(time.Now()) {
		return nil, ErrAdminUnauthorized
	}
	account, err := s.repo.GetByID(ctx, item.AdminID)
	if err != nil {
		return nil, err
	}
	if !account.IsEnabled() {
		return nil, ErrAdminUnauthorized
	}
	return account, nil
}

// List 分页返回管理端账号，支持按姓名、用户名、状态、是否超级管理员和时间筛选。
func (s *AdminAccountService) List(ctx context.Context, filter repository.AdminAccountListFilter, page, pageSize int) (*AdminAccountListResult, error) {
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
	return &AdminAccountListResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}
