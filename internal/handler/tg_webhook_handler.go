package handler

import (
	"io"
	"net/http"
	"strconv"
	"strings"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

const telegramWebhookPrefix = "telegram"

// TgWebhookHandler 接收 Telegram 回调。
type TgWebhookHandler struct {
	service *service.TgBotService
}

func NewTgWebhookHandler(cfg *config.Config) *TgWebhookHandler {
	return &TgWebhookHandler{service: service.NewTgBotService(cfg)}
}

// Receive POST /tgwebhook/telegram%d
func (h *TgWebhookHandler) Receive(c *gin.Context) {
	id, ok := parseTelegramWebhookID(c.Param("name"))
	if !ok {
		response.NotFound(c, "bot not found")
		return
	}

	bot, err := h.service.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Internal(c, "query bot failed")
		return
	}
	if bot == nil {
		response.NotFound(c, "bot not found")
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	logger.Info("telegram webhook received", "bot_id", bot.ID, "body", string(body))
	c.Status(http.StatusOK)
}

func parseTelegramWebhookID(name string) (uint64, bool) {
	if !strings.HasPrefix(name, telegramWebhookPrefix) {
		return 0, false
	}
	raw := strings.TrimPrefix(name, telegramWebhookPrefix)
	if raw == "" {
		return 0, false
	}
	for _, ch := range raw {
		if ch < '0' || ch > '9' {
			return 0, false
		}
	}
	id, err := strconv.ParseUint(raw, 10, 64)
	if err != nil || id == 0 {
		return 0, false
	}
	return id, true
}
