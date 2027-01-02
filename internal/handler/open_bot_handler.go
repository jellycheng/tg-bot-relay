package handler

import (
	"errors"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/middleware"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

// OpenBotHandler 对外 Bot 接口。
type OpenBotHandler struct {
	botService *service.TgBotService
}

func NewOpenBotHandler(cfg *config.Config) *OpenBotHandler {
	return &OpenBotHandler{botService: service.NewTgBotService(cfg)}
}

type openBotIDRequest struct {
	ID uint64 `json:"id"`
}

type openBotCreateRequest struct {
	SecretToken string `json:"secret_token"`
	Name        string `json:"name"`
	BotToken    string `json:"bot_token"`
	RelayURL    string `json:"relay_url"`
	Remark      string `json:"remark"`
}

type openBotUpdateRequest struct {
	ID          uint64  `json:"id"`
	SecretToken *string `json:"secret_token"`
	Name        *string `json:"name"`
	BotToken    *string `json:"bot_token"`
	RelayURL    *string `json:"relay_url"`
	Remark      *string `json:"remark"`
}

type openBotListRequest struct {
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	SecretToken string `json:"secret_token"`
	Status      *int8  `json:"status"`
}

type openBotStatusRequest struct {
	ID     uint64 `json:"id"`
	Status *int8  `json:"status"`
}

func (h *OpenBotHandler) appFromContext(c *gin.Context) (string, bool) {
	app, ok := middleware.AppFromContext(c)
	if !ok {
		return "", false
	}
	return app.AppID, true
}

// Create POST /api/v1/bots
func (h *OpenBotHandler) Create(c *gin.Context) {
	clientAppID, ok := h.appFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	var req openBotCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	detail, err := h.botService.CreateOpen(c.Request.Context(), clientAppID, req.SecretToken, req.BotToken, req.Name, req.RelayURL, req.Remark)
	if err != nil {
		writeOpenBotError(c, err, "create bot failed")
		return
	}
	response.OK(c, detail)
}

// Detail POST /api/v1/bots/detail
func (h *OpenBotHandler) Detail(c *gin.Context) {
	clientAppID, ok := h.appFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	var req openBotIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	detail, err := h.botService.GetOpenDetailView(c.Request.Context(), clientAppID, req.ID)
	if err != nil {
		writeOpenBotError(c, err, "get bot detail failed")
		return
	}
	response.OK(c, detail)
}

// Update POST /api/v1/bots/update
func (h *OpenBotHandler) Update(c *gin.Context) {
	clientAppID, ok := h.appFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	var req openBotUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	detail, err := h.botService.UpdateOpen(c.Request.Context(), clientAppID, req.ID, req.SecretToken, req.Name, req.BotToken, req.RelayURL, req.Remark)
	if err != nil {
		writeOpenBotError(c, err, "update bot failed")
		return
	}
	response.OK(c, detail)
}

// List POST /api/v1/bots/list
func (h *OpenBotHandler) List(c *gin.Context) {
	clientAppID, ok := h.appFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	var req openBotListRequest
	if err := bindOptionalJSON(c, &req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	filter := repository.TgBotListFilter{
		ID:          req.ID,
		Name:        req.Name,
		SecretToken: req.SecretToken,
	}
	if req.Status != nil {
		if *req.Status != model.TgBotStatusDisabled && *req.Status != model.TgBotStatusEnabled {
			response.BadRequest(c, "invalid status")
			return
		}
		filter.Status = req.Status
	}
	result, err := h.botService.ListOpen(c.Request.Context(), clientAppID, filter, req.Page, req.PageSize)
	if err != nil {
		writeOpenBotError(c, err, "list bots failed")
		return
	}
	response.OK(c, gin.H{
		"list":      model.TgBotsToOpenListItems(result.List),
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// SetStatus POST /api/v1/bots/status
func (h *OpenBotHandler) SetStatus(c *gin.Context) {
	clientAppID, ok := h.appFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	var req openBotStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	if req.Status == nil {
		response.BadRequest(c, "status is required")
		return
	}
	detail, err := h.botService.SetStatusOpen(c.Request.Context(), clientAppID, req.ID, *req.Status)
	if err != nil {
		writeOpenBotError(c, err, "update bot status failed")
		return
	}
	response.OK(c, detail)
}

// SetWebhook POST /api/v1/bots/webhook
func (h *OpenBotHandler) SetWebhook(c *gin.Context) {
	clientAppID, ok := h.appFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	var req openBotIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	detail, err := h.botService.SetWebhookOpen(c.Request.Context(), clientAppID, req.ID)
	if err != nil {
		writeOpenBotError(c, err, "set webhook failed")
		return
	}
	response.OK(c, detail)
}

// DeleteWebhook POST /api/v1/bots/webhook/delete
func (h *OpenBotHandler) DeleteWebhook(c *gin.Context) {
	clientAppID, ok := h.appFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	var req openBotIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	detail, err := h.botService.DeleteWebhookOpen(c.Request.Context(), clientAppID, req.ID)
	if err != nil {
		writeOpenBotError(c, err, "delete webhook failed")
		return
	}
	response.OK(c, detail)
}

func writeOpenBotError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrTgBotParam):
		response.BadRequest(c, err.Error())
	case errors.Is(err, service.ErrTgBotSecretTaken):
		response.BadRequest(c, "secret_token already exists")
	case errors.Is(err, service.ErrTgBotWebhook):
		response.BadRequest(c, "set webhook failed")
	case errors.Is(err, service.ErrTgBotDeleteWebhook):
		response.BadRequest(c, "delete webhook failed")
	case errors.Is(err, service.ErrTgBotNotFound):
		response.NotFound(c, "bot not found")
	default:
		response.Internal(c, fallback)
	}
}