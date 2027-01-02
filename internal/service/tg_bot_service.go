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
	"tg-bot-relay/internal/thirdparty"
	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/utils"

	"github.com/go-sql-driver/mysql"
)

var (
	ErrTgBotParam       = errors.New("invalid tg bot params")
	ErrTgBotNotFound    = errors.New("tg bot not found")
	ErrTgBotSecretTaken = errors.New("secret token already exists")
	ErrTgBotWebhook       = errors.New("set webhook failed")
	ErrTgBotDeleteWebhook = errors.New("delete webhook failed")
	ErrTgBotAppNotFound   = errors.New("app not found")
	ErrTgBotAppDisabled   = errors.New("app is disabled")
)

// TgBotListResult 管理端 Bot 列表。
type TgBotListResult struct {
	List     []model.TgBot
	Total    int64
	Page     int
	PageSize int
}

// TgBotService TG Bot 配置业务。
type TgBotService struct {
	repo    *repository.TgBotRepository
	appRepo *repository.AppRepository
	logRepo *repository.TelegramAPILogRepository
	cfg     *config.Config
}

func NewTgBotService(cfg *config.Config) *TgBotService {
	secret := ""
	if cfg != nil {
		secret = cfg.Crypto.Secret
	}
	return &TgBotService{
		repo:    repository.NewTgBotRepository(secret),
		appRepo: repository.NewAppRepository(secret),
		logRepo: repository.NewTelegramAPILogRepository(),
		cfg:     cfg,
	}
}

func (s *TgBotService) Create(ctx context.Context, secretToken, botToken, name, relayURL, remark, appID string) (*model.TgBot, error) {
	secretToken = strings.TrimSpace(secretToken)
	botToken = strings.TrimSpace(botToken)
	name = strings.TrimSpace(name)
	relayURL = strings.TrimSpace(relayURL)
	remark = strings.TrimSpace(remark)
	if err := validateTgBotFields(secretToken, botToken, name, relayURL, remark, true); err != nil {
		return nil, err
	}
	appID = strings.TrimSpace(appID)
	if err := s.validateBotAppID(ctx, appID); err != nil {
		return nil, err
	}

	existed, err := s.repo.GetBySecretToken(ctx, secretToken)
	if err != nil {
		return nil, err
	}
	if existed != nil {
		return nil, ErrTgBotSecretTaken
	}

	bot := &model.TgBot{
		SecretToken: secretToken,
		Name:        name,
		BotToken:    botToken,
		RelayURL:    relayURL,
		Remark:      remark,
		Status:      model.TgBotStatusEnabled,
		AppID:       appID,
	}
	if err := s.repo.Create(ctx, bot); err != nil {
		if isDuplicateKey(err) {
			return nil, ErrTgBotSecretTaken
		}
		return nil, err
	}
	return s.repo.GetByID(ctx, bot.ID)
}

func (s *TgBotService) Update(ctx context.Context, id uint64, secretToken, name, botToken, relayURL, remark, appID *string) (*model.TgBot, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrTgBotParam)
	}
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrTgBotNotFound
	}

	nextSecret := current.SecretToken
	nextName := current.Name
	nextRelay := current.RelayURL
	nextRemark := current.Remark
	nextToken := ""
	updateToken := false
	if secretToken != nil {
		nextSecret = strings.TrimSpace(*secretToken)
	}
	if name != nil {
		nextName = strings.TrimSpace(*name)
	}
	if relayURL != nil {
		nextRelay = strings.TrimSpace(*relayURL)
	}
	if remark != nil {
		nextRemark = strings.TrimSpace(*remark)
	}
	if botToken != nil {
		nextToken = strings.TrimSpace(*botToken)
		updateToken = true
	}
	if err := validateTgBotFields(nextSecret, nextToken, nextName, nextRelay, nextRemark, updateToken); err != nil {
		return nil, err
	}
	if appID != nil {
		if err := s.validateBotAppID(ctx, strings.TrimSpace(*appID)); err != nil {
			return nil, err
		}
	}

	if nextSecret != current.SecretToken {
		existed, err := s.repo.GetBySecretToken(ctx, nextSecret)
		if err != nil {
			return nil, err
		}
		if existed != nil && existed.ID != id {
			return nil, ErrTgBotSecretTaken
		}
	}

	if err := s.repo.Update(ctx, id, nextSecret, nextName, nextToken, nextRelay, nextRemark, updateToken, appID); err != nil {
		if isDuplicateKey(err) {
			return nil, ErrTgBotSecretTaken
		}
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *TgBotService) List(ctx context.Context, filter repository.TgBotListFilter, page, pageSize int) (*TgBotListResult, error) {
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
	return &TgBotListResult{List: list, Total: total, Page: page, PageSize: pageSize}, nil
}

// GetByID 按 id 读取 Bot。不存在时返回 nil, nil。
func (s *TgBotService) GetByID(ctx context.Context, id uint64) (*model.TgBot, error) {
	if id == 0 {
		return nil, nil
	}
	return s.repo.GetByID(ctx, id)
}

// GetDetail 管理端 Bot 详情。不存在时返回 ErrTgBotNotFound。
func (s *TgBotService) GetDetail(ctx context.Context, id uint64) (*model.TgBot, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrTgBotParam)
	}
	bot, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if bot == nil {
		return nil, ErrTgBotNotFound
	}
	return bot, nil
}

// GetDetailView 管理端 Bot 详情（含 bot_token 与按配置生成的 webhook_url）。
func (s *TgBotService) GetDetailView(ctx context.Context, id uint64) (*model.TgBotDetail, error) {
	bot, err := s.GetDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	webhookURL := s.webhookURLForBot(bot.ID)
	return model.TgBotToDetail(bot, webhookURL), nil
}

func (s *TgBotService) getBotOwnedByApp(ctx context.Context, clientAppID string, id uint64) (*model.TgBot, error) {
	bot, err := s.GetDetail(ctx, id)
	if err != nil {
		return nil, err
	}
	clientAppID = strings.TrimSpace(clientAppID)
	if clientAppID == "" || strings.TrimSpace(bot.AppID) != clientAppID {
		return nil, ErrTgBotNotFound
	}
	return bot, nil
}

func (s *TgBotService) botToOpenDetail(bot *model.TgBot) *model.TgBotOpenDetail {
	if bot == nil {
		return nil
	}
	return model.TgBotToOpenDetail(bot, s.webhookURLForBot(bot.ID))
}

// GetOpenDetailView 对外 Bot 详情（含解密后的 bot_token）。
func (s *TgBotService) GetOpenDetailView(ctx context.Context, clientAppID string, id uint64) (*model.TgBotOpenDetail, error) {
	bot, err := s.getBotOwnedByApp(ctx, clientAppID, id)
	if err != nil {
		return nil, err
	}
	return s.botToOpenDetail(bot), nil
}

// OpenBotListResult 对外 Bot 列表。
type OpenBotListResult struct {
	List     []model.TgBot
	Total    int64
	Page     int
	PageSize int
}

func (s *TgBotService) ListOpen(ctx context.Context, clientAppID string, filter repository.TgBotListFilter, page, pageSize int) (*OpenBotListResult, error) {
	clientAppID = strings.TrimSpace(clientAppID)
	if clientAppID == "" {
		return nil, fmt.Errorf("%w: app_id is required", ErrTgBotParam)
	}
	filter.AppID = clientAppID
	result, err := s.List(ctx, filter, page, pageSize)
	if err != nil {
		return nil, err
	}
	return &OpenBotListResult{
		List:     result.List,
		Total:    result.Total,
		Page:     result.Page,
		PageSize: result.PageSize,
	}, nil
}

func (s *TgBotService) CreateOpen(ctx context.Context, clientAppID, secretToken, botToken, name, relayURL, remark string) (*model.TgBotOpenDetail, error) {
	clientAppID = strings.TrimSpace(clientAppID)
	if clientAppID == "" {
		return nil, fmt.Errorf("%w: app_id is required", ErrTgBotParam)
	}
	bot, err := s.Create(ctx, secretToken, botToken, name, relayURL, remark, clientAppID)
	if err != nil {
		return nil, err
	}
	return s.botToOpenDetail(bot), nil
}

func (s *TgBotService) UpdateOpen(ctx context.Context, clientAppID string, id uint64, secretToken, name, botToken, relayURL, remark *string) (*model.TgBotOpenDetail, error) {
	if _, err := s.getBotOwnedByApp(ctx, clientAppID, id); err != nil {
		return nil, err
	}
	bot, err := s.Update(ctx, id, secretToken, name, botToken, relayURL, remark, nil)
	if err != nil {
		return nil, err
	}
	return s.botToOpenDetail(bot), nil
}

func (s *TgBotService) SetStatusOpen(ctx context.Context, clientAppID string, id uint64, status int8) (*model.TgBotOpenDetail, error) {
	if _, err := s.getBotOwnedByApp(ctx, clientAppID, id); err != nil {
		return nil, err
	}
	bot, err := s.SetStatus(ctx, id, status)
	if err != nil {
		return nil, err
	}
	return s.botToOpenDetail(bot), nil
}

func (s *TgBotService) SetWebhookOpen(ctx context.Context, clientAppID string, id uint64) (*model.TgBotOpenDetail, error) {
	if _, err := s.getBotOwnedByApp(ctx, clientAppID, id); err != nil {
		return nil, err
	}
	bot, err := s.SetWebhook(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.botToOpenDetail(bot), nil
}

func (s *TgBotService) DeleteWebhookOpen(ctx context.Context, clientAppID string, id uint64) (*model.TgBotOpenDetail, error) {
	if _, err := s.getBotOwnedByApp(ctx, clientAppID, id); err != nil {
		return nil, err
	}
	bot, err := s.DeleteWebhook(ctx, id)
	if err != nil {
		return nil, err
	}
	return s.botToOpenDetail(bot), nil
}

func (s *TgBotService) webhookURLForBot(id uint64) string {
	if s.cfg == nil {
		return ""
	}
	u, err := s.cfg.TelegramWebhookURL(id)
	if err != nil {
		return ""
	}
	return u
}

func (s *TgBotService) SetStatus(ctx context.Context, id uint64, status int8) (*model.TgBot, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrTgBotParam)
	}
	if status != model.TgBotStatusDisabled && status != model.TgBotStatusEnabled {
		return nil, fmt.Errorf("%w: invalid status", ErrTgBotParam)
	}
	current, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if current == nil {
		return nil, ErrTgBotNotFound
	}
	if err := s.repo.UpdateStatus(ctx, id, status); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

// SetWebhook 同步调用 Telegram setWebhook，并按返回结果更新 webhook_status。
func (s *TgBotService) SetWebhook(ctx context.Context, id uint64) (*model.TgBot, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrTgBotParam)
	}

	bot, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if bot == nil {
		return nil, ErrTgBotNotFound
	}
	webhookURL, err := s.cfg.TelegramWebhookURL(bot.ID)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrTgBotParam, err.Error())
	}

	call, err := thirdparty.SetTelegramWebhook(bot.BotToken, webhookURL, bot.SecretToken)
	s.saveTelegramAPILog(context.WithoutCancel(ctx), bot.ID, call)
	webhookStatus := model.TgBotWebhookStatusSuccess
	if err != nil {
		webhookStatus = model.TgBotWebhookStatusFailed
		logger.Error("set telegram webhook failed", "bot_id", bot.ID, "err", redactBotToken(err, bot.BotToken))
	}
	if updateErr := s.repo.UpdateWebhookStatus(ctx, bot.ID, webhookStatus); updateErr != nil {
		return nil, updateErr
	}
	if err != nil {
		return nil, ErrTgBotWebhook
	}
	return s.repo.GetByID(ctx, bot.ID)
}

// DeleteWebhook 同步调用 Telegram deleteWebhook，成功后将 webhook_status 标为取消设置。
func (s *TgBotService) DeleteWebhook(ctx context.Context, id uint64) (*model.TgBot, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrTgBotParam)
	}

	bot, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if bot == nil {
		return nil, ErrTgBotNotFound
	}

	call, err := thirdparty.DeleteTelegramWebhook(bot.BotToken)
	s.saveTelegramAPILog(context.WithoutCancel(ctx), bot.ID, call)
	if err != nil {
		logger.Error("delete telegram webhook failed", "bot_id", bot.ID, "err", redactBotToken(err, bot.BotToken))
		return nil, ErrTgBotDeleteWebhook
	}
	if err := s.repo.UpdateWebhookStatus(ctx, bot.ID, model.TgBotWebhookStatusCancelled); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, bot.ID)
}

func (s *TgBotService) saveTelegramAPILog(ctx context.Context, botID uint64, call thirdparty.APICall) {
	if call.Method == "" {
		return
	}
	success := model.TelegramAPILogFailed
	if call.Success {
		success = model.TelegramAPILogSuccess
	}
	item := &model.TelegramAPILog{
		BotID:          botID,
		APIMethod:      call.Method,
		RequestParams:  call.RequestParams,
		ResponseResult: call.ResponseResult,
		Success:        success,
		ErrorMessage:   call.ErrorMessage,
	}
	if err := s.logRepo.Create(ctx, item); err != nil {
		logger.Error("save telegram api log failed", "bot_id", botID, "api_method", call.Method, "err", err)
	}
}

func redactBotToken(err error, botToken string) string {
	if err == nil {
		return ""
	}
	msg := err.Error()
	if botToken == "" {
		return msg
	}
	return strings.ReplaceAll(msg, botToken, "***")
}

func (s *TgBotService) validateBotAppID(ctx context.Context, appID string) error {
	appID = strings.TrimSpace(appID)
	if appID == "" {
		return nil
	}
	app, err := s.appRepo.GetByAppID(ctx, appID)
	if err != nil {
		return err
	}
	if app == nil {
		return ErrTgBotAppNotFound
	}
	if !app.IsEnabled() {
		return ErrTgBotAppDisabled
	}
	return nil
}

func validateTgBotFields(secretToken, botToken, name, relayURL, remark string, requireToken bool) error {
	if secretToken == "" {
		return fmt.Errorf("%w: secret_token is required", ErrTgBotParam)
	}
	if utf8.RuneCountInString(secretToken) > 256 {
		return fmt.Errorf("%w: secret_token is too long", ErrTgBotParam)
	}
	if requireToken && botToken == "" {
		return fmt.Errorf("%w: bot_token is required", ErrTgBotParam)
	}
	if utf8.RuneCountInString(name) > 128 {
		return fmt.Errorf("%w: name is too long", ErrTgBotParam)
	}
	if utf8.RuneCountInString(relayURL) > 512 {
		return fmt.Errorf("%w: relay_url is too long", ErrTgBotParam)
	}
	if relayURL != "" && !utils.IsHTTPURL(relayURL) {
		return fmt.Errorf("%w: relay_url must be http or https", ErrTgBotParam)
	}
	if utf8.RuneCountInString(remark) > 255 {
		return fmt.Errorf("%w: remark is too long", ErrTgBotParam)
	}
	return nil
}

func isDuplicateKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
