package handler

import (
	"crypto/subtle"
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

const (
	telegramWebhookPrefix        = "telegram"
	telegramWebhookSecretHeader  = "X-Telegram-Bot-Api-Secret-Token"
)

// TgWebhookHandler 接收 Telegram 回调。
type TgWebhookHandler struct {
	botService            *service.TgBotService
	illegalRequestService *service.IllegalRequestService
	messageService        *service.MessageService
}

func NewTgWebhookHandler(cfg *config.Config) *TgWebhookHandler {
	return &TgWebhookHandler{
		botService:            service.NewTgBotService(cfg),
		illegalRequestService: service.NewIllegalRequestService(),
		messageService:        service.NewMessageService(),
	}
}

// Receive POST /tgwebhook/telegram%d
func (h *TgWebhookHandler) Receive(c *gin.Context) {
	id, ok := parseTelegramWebhookID(c.Param("name"))
	if !ok {
		response.NotFound(c, "bot not found")
		return
	}

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	bot, err := h.botService.GetByID(c.Request.Context(), id)
	if err != nil {
		response.Internal(c, "query bot failed")
		return
	}
	if bot == nil {
		response.NotFound(c, "bot not found")
		return
	}

	headerToken := strings.TrimSpace(c.GetHeader(telegramWebhookSecretHeader))
	if !secretTokenMatches(bot.SecretToken, headerToken) {
		if len(body) > 0 {
			h.illegalRequestService.Record(
				c.Request.Context(),
				requestURL(c),
				c.Request.Method,
				string(body),
			)
		}
		response.Unauthorized(c, "invalid secret token")
		return
	}

	if _, err := h.messageService.RecordValidatedWebhook(
		c.Request.Context(),
		bot,
		requestURL(c),
		c.Request.Method,
		string(body),
	); err != nil {
		logger.Error("save validated webhook message failed", "bot_id", bot.ID, "err", err)
		response.Internal(c, "save message failed")
		return
	}

	logger.Info("telegram webhook received", "bot_id", bot.ID, "body", string(body))
	c.Status(http.StatusOK)
}

func secretTokenMatches(expected, got string) bool {
	if expected == "" {
		return false
	}
	if len(expected) != len(got) {
		return false
	}
	return subtle.ConstantTimeCompare([]byte(expected), []byte(got)) == 1
}

func requestURL(c *gin.Context) string {
	if c == nil || c.Request == nil || c.Request.URL == nil {
		return ""
	}
	uri := c.Request.URL.RequestURI()
	host := strings.TrimSpace(c.Request.Host)
	if host == "" {
		return uri
	}
	scheme := "http"
	if c.Request.TLS != nil {
		scheme = "https"
	} else if proto := strings.TrimSpace(c.GetHeader("X-Forwarded-Proto")); proto != "" {
		scheme = proto
	}
	return scheme + "://" + host + uri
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