package service

import (
	"context"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
)

// ManageDashboardStats 管理端概览页统计。
type ManageDashboardStats struct {
	BotTotal       int64 `json:"bot_total"`
	BotEnabled     int64 `json:"bot_enabled"`
	WebhookSuccess int64 `json:"webhook_success"`
	AdminTotal     int64 `json:"admin_total"`
}

// ManageDashboardService 概览统计。
type ManageDashboardService struct {
	botRepo   *repository.TgBotRepository
	adminRepo *repository.AdminAccountRepository
}

func NewManageDashboardService(cfg *config.Config) *ManageDashboardService {
	secret := ""
	if cfg != nil {
		secret = cfg.Crypto.Secret
	}
	return &ManageDashboardService{
		botRepo:   repository.NewTgBotRepository(secret),
		adminRepo: repository.NewAdminAccountRepository(),
	}
}

func (s *ManageDashboardService) Stats(ctx context.Context) (*ManageDashboardStats, error) {
	botTotal, err := s.botRepo.Count(ctx, repository.TgBotListFilter{})
	if err != nil {
		return nil, err
	}
	enabled := model.TgBotStatusEnabled
	botEnabled, err := s.botRepo.Count(ctx, repository.TgBotListFilter{Status: &enabled})
	if err != nil {
		return nil, err
	}
	webhookOK := model.TgBotWebhookStatusSuccess
	webhookSuccess, err := s.botRepo.Count(ctx, repository.TgBotListFilter{WebhookStatus: &webhookOK})
	if err != nil {
		return nil, err
	}
	adminTotal, err := s.adminRepo.Count(ctx, repository.AdminAccountListFilter{})
	if err != nil {
		return nil, err
	}
	return &ManageDashboardStats{
		BotTotal:       botTotal,
		BotEnabled:     botEnabled,
		WebhookSuccess: webhookSuccess,
		AdminTotal:     adminTotal,
	}, nil
}