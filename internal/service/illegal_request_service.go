package service

import (
	"context"
	"strings"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/pkg/logger"
)

// IllegalRequestService 非法请求记录。
type IllegalRequestService struct {
	repo *repository.IllegalRequestLogRepository
}

func NewIllegalRequestService() *IllegalRequestService {
	return &IllegalRequestService{repo: repository.NewIllegalRequestLogRepository()}
}

// Record 写入非法请求记录。
func (s *IllegalRequestService) Record(ctx context.Context, url, method, body string) {
	if s == nil || s.repo == nil {
		return
	}
	item := &model.IllegalRequestLog{
		URL:    url,
		Method: strings.TrimSpace(method),
		Body:   body,
	}
	if err := s.repo.Create(ctx, item); err != nil {
		logger.Error("save illegal request log failed", "url", url, "method", method, "err", err)
	}
}