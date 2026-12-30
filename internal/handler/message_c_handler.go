package handler

import (
	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

// MessageCHandler C 端消息控制器。当前仅保留分层骨架，业务路由后续接入。
type MessageCHandler struct {
	cfg     *config.Config
	service *service.MessageService
}

func NewMessageCHandler(cfg *config.Config) *MessageCHandler {
	return &MessageCHandler{
		cfg:     cfg,
		service: service.NewMessageService(),
	}
}

func (h *MessageCHandler) GetMessageInfo(c *gin.Context) {
	batchNo := c.Query("batch_no")
	if batchNo == "" {
		response.BadRequest(c, "批次单号不能为空")
		return
	}

	message, err := h.service.GetByBatchNo(c.Request.Context(), batchNo)
	if err != nil {
		response.Internal(c, "获取消息详情失败")
		return
	}
	if message == nil {
		response.NotFound(c, "消息不存在")
		return
	}
	response.OK(c, message)
}
