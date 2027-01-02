package handler

import (
	"errors"

	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

const messageListRelayStatusUnlimited int8 = -1

type messageDetailRequest struct {
	ID uint64 `json:"id"`
}

type messageListRequest struct {
	Page             int    `json:"page"`
	PageSize         int    `json:"page_size"`
	BotID            uint64 `json:"bot_id"`
	RelayStatus      *int8  `json:"relay_status"`
	StartTime        string `json:"start_time"`
	EndTime          string `json:"end_time"`
	UpdatedStartTime string `json:"updated_start_time"`
	UpdatedEndTime   string `json:"updated_end_time"`
}

// ManageMessageHandler 管理端 message 查询。
type ManageMessageHandler struct {
	service *service.MessageService
}

func NewManageMessageHandler() *ManageMessageHandler {
	return &ManageMessageHandler{
		service: service.NewMessageService(),
	}
}

// Detail POST /api/manage/v1/messages/detail
func (h *ManageMessageHandler) Detail(c *gin.Context) {
	var req messageDetailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	item, err := h.service.GetDetail(c.Request.Context(), req.ID)
	if err != nil {
		writeMessageError(c, err, "get message detail failed")
		return
	}
	response.OK(c, item)
}

// List POST /api/manage/v1/messages/list
func (h *ManageMessageHandler) List(c *gin.Context) {
	var req messageListRequest
	if err := bindOptionalJSON(c, &req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	filter, err := parseMessageListFilter(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	result, err := h.service.List(c.Request.Context(), filter, req.Page, req.PageSize)
	if err != nil {
		response.Internal(c, "list messages failed")
		return
	}
	response.OK(c, gin.H{
		"list":      result.List,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

func parseMessageListFilter(req messageListRequest) (repository.MessageListFilter, error) {
	filter := repository.MessageListFilter{
		BotID: req.BotID,
	}
	if req.RelayStatus != nil && *req.RelayStatus != messageListRelayStatusUnlimited {
		st := *req.RelayStatus
		if st != model.MessageRelayStatusPending &&
			st != model.MessageRelayStatusSuccess &&
			st != model.MessageRelayStatusFailed {
			return filter, errors.New("invalid relay_status")
		}
		filter.RelayStatus = &st
	}

	startTime, err := parseListTime(req.StartTime, false)
	if err != nil {
		return filter, errors.New("invalid start_time")
	}
	endTime, err := parseListTime(req.EndTime, true)
	if err != nil {
		return filter, errors.New("invalid end_time")
	}
	if startTime != nil && endTime != nil && startTime.After(*endTime) {
		return filter, errors.New("start_time cannot be after end_time")
	}
	filter.CreatedStartTime = startTime
	filter.CreatedEndTime = endTime

	updatedStart, err := parseListTime(req.UpdatedStartTime, false)
	if err != nil {
		return filter, errors.New("invalid updated_start_time")
	}
	updatedEnd, err := parseListTime(req.UpdatedEndTime, true)
	if err != nil {
		return filter, errors.New("invalid updated_end_time")
	}
	if updatedStart != nil && updatedEnd != nil && updatedStart.After(*updatedEnd) {
		return filter, errors.New("updated_start_time cannot be after updated_end_time")
	}
	filter.UpdatedStartTime = updatedStart
	filter.UpdatedEndTime = updatedEnd

	return filter, nil
}

func writeMessageError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrMessageParam):
		response.BadRequest(c, err.Error())
	case errors.Is(err, service.ErrMessageNotFound):
		response.NotFound(c, "message not found")
	default:
		response.Internal(c, fallback)
	}
}