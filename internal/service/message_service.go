package service

import (
	"context"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
)

// MessageService 消息业务。
type MessageService struct {
	repo *repository.MessageRepository
}

func NewMessageService() *MessageService {
	return &MessageService{
		repo: repository.NewMessageRepository(),
	}
}

func (s *MessageService) GetByBatchNo(ctx context.Context, batchNo string) (*model.Message, error) {
	return s.repo.GetByBatchNo(ctx, batchNo)
}
