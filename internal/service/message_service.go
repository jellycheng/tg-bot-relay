package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
)

var (
	ErrMessageParam    = errors.New("invalid message params")
	ErrMessageNotFound = errors.New("message not found")
)

// MessageListResult 管理端 message 分页列表。
type MessageListResult struct {
	List     []model.Message
	Total    int64
	Page     int
	PageSize int
}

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
		RelayCount:     0,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		return nil, err
	}
	return item, nil
}

// GetDetail 按 id 查询单条 message。
func (s *MessageService) GetDetail(ctx context.Context, id uint64) (*model.Message, error) {
	if id == 0 {
		return nil, fmt.Errorf("%w: id is required", ErrMessageParam)
	}
	item, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, ErrMessageNotFound
	}
	return item, nil
}

// List 分页查询 message，支持 bot_id、relay_status、创建/更新时间范围。
func (s *MessageService) List(ctx context.Context, filter repository.MessageListFilter, page, pageSize int) (*MessageListResult, error) {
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
	return &MessageListResult{
		List:     list,
		Total:    total,
		Page:     page,
		PageSize: pageSize,
	}, nil
}