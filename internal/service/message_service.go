package service

import (
	"context"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
)

// MessageService 合法 TG 回调消息。
type MessageService struct {
	repo *repository.MessageRepository
}

func NewMessageService() *MessageService {
	return &MessageService{
		repo: repository.NewMessageRepository(),
	}
}

// RecordValidatedWebhook 保存 Secret Token 校验通过后的回调。
func (s *MessageService) RecordValidatedWebhook(ctx context.Context, bot *model.TgBot, url, method, body string) (*model.Message, error) {
	if bot == nil || bot.ID == 0 {
		return nil, ErrTgBotParam
	}
	item := &model.Message{
		BotID:          bot.ID,
		URL:            url,
		Method:         strings.TrimSpace(method),
		Body:           body,
		RelayURL:       strings.TrimSpace(bot.RelayURL),
		RelayStatus:    model.MessageRelayStatusPending,
		RelayFailCount: 0,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}