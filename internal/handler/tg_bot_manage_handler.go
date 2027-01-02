package handler

import (
	"errors"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

// TgBotManageHandler 管理端 TG Bot 控制器。
type TgBotManageHandler struct {
	service *service.TgBotService
}

func NewTgBotManageHandler(cfg *config.Config) *TgBotManageHandler {
	return &TgBotManageHandler{service: service.NewTgBotService(cfg)}
}

type tgBotCreateRequest struct {
	SecretToken string `json:"secret_token"`
	Name        string `json:"name"`
	BotToken    string `json:"bot_token"`
	RelayURL    string `json:"relay_url"`
	Remark      string `json:"remark"`
	AppID       string `json:"app_id"`
}

type tgBotUpdateRequest struct {
	ID          uint64  `json:"id"`
	SecretToken *string `json:"secret_token"`
	Name        *string `json:"name"`
	BotToken    *string `json:"bot_token"`
	RelayURL    *string `json:"relay_url"`
	Remark      *string `json:"remark"`
	AppID       *string `json:"app_id"`
}

type tgBotListRequest struct {
	Page        int    `json:"page"`
	PageSize    int    `json:"page_size"`
	ID          uint64 `json:"id"`
	Name        string `json:"name"`
	SecretToken string `json:"secret_token"`
	Status      *int8  `json:"status"`
	AppID       string `json:"app_id"`
}

type tgBotStatusRequest struct {
	ID     uint64 `json:"id"`
	Status *int8  `json:"status"`
}

type tgBotWebhookRequest struct {
	ID uint64 `json:"id"`
}

// Create POST /api/manage/v1/bots
func (h *TgBotManageHandler) Create(c *gin.Context) {
	var req tgBotCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	bot, err := h.service.Create(c.Request.Context(), req.SecretToken, req.BotToken, req.Name, req.RelayURL, req.Remark, req.AppID)
	if err != nil {
		writeTgBotError(c, err, "create bot failed")
		return
	}
	response.OK(c, bot)
}

// Detail POST /api/manage/v1/bots/detail
func (h *TgBotManageHandler) Detail(c *gin.Context) {
	var req tgBotWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	detail, err := h.service.GetDetailView(c.Request.Context(), req.ID)
	if err != nil {
		writeTgBotError(c, err, "get bot detail failed")
		return
	}
	response.OK(c, detail)
}

// Update POST /api/manage/v1/bots/update
func (h *TgBotManageHandler) Update(c *gin.Context) {
	var req tgBotUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	bot, err := h.service.Update(c.Request.Context(), req.ID, req.SecretToken, req.Name, req.BotToken, req.RelayURL, req.Remark, req.AppID)
	if err != nil {
		writeTgBotError(c, err, "update bot failed")
		return
	}
	response.OK(c, bot)
}

// List POST /api/manage/v1/bots/list
func (h *TgBotManageHandler) List(c *gin.Context) {
	var req tgBotListRequest
	if err := bindOptionalJSON(c, &req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	filter := repository.TgBotListFilter{
		ID:          req.ID,
		Name:        req.Name,
		SecretToken: req.SecretToken,
		AppID:       req.AppID,
	}
	if req.Status != nil {
		if *req.Status != model.TgBotStatusDisabled && *req.Status != model.TgBotStatusEnabled {
			response.BadRequest(c, "invalid status")
			return
		}
		filter.Status = req.Status
	}
	result, err := h.service.List(c.Request.Context(), filter, req.Page, req.PageSize)
	if err != nil {
		response.Internal(c, "list bots failed")
		return
	}
	response.OK(c, gin.H{
		"list":      model.TgBotsToListRows(result.List),
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// SetStatus POST /api/manage/v1/bots/status
func (h *TgBotManageHandler) SetStatus(c *gin.Context) {
	var req tgBotStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	if req.Status == nil {
		response.BadRequest(c, "status is required")
		return
	}
	bot, err := h.service.SetStatus(c.Request.Context(), req.ID, *req.Status)
	if err != nil {
		writeTgBotError(c, err, "update bot status failed")
		return
	}
	response.OK(c, bot)
}

// SetWebhook POST /api/manage/v1/bots/webhook
func (h *TgBotManageHandler) SetWebhook(c *gin.Context) {
	var req tgBotWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	bot, err := h.service.SetWebhook(c.Request.Context(), req.ID)
	if err != nil {
		writeTgBotError(c, err, "set webhook failed")
		return
	}
	response.OK(c, bot)
}

// DeleteWebhook POST /api/manage/v1/bots/webhook/delete
func (h *TgBotManageHandler) DeleteWebhook(c *gin.Context) {
	var req tgBotWebhookRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	bot, err := h.service.DeleteWebhook(c.Request.Context(), req.ID)
	if err != nil {
		writeTgBotError(c, err, "delete webhook failed")
		return
	}
	response.OK(c, bot)
}

func writeTgBotError(c *gin.Context, err error, fallback string) {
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
	case errors.Is(err, service.ErrTgBotAppNotFound):
		response.BadRequest(c, "app not found")
	case errors.Is(err, service.ErrTgBotAppDisabled):
		response.BadRequest(c, "app is disabled")
	default:
		response.Internal(c, fallback)
	}
}
