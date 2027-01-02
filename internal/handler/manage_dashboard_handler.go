package handler

import (
	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

// ManageDashboardHandler 管理端概览统计。
type ManageDashboardHandler struct {
	service *service.ManageDashboardService
}

func NewManageDashboardHandler(cfg *config.Config) *ManageDashboardHandler {
	return &ManageDashboardHandler{
		service: service.NewManageDashboardService(cfg),
	}
}

// Stats POST /api/manage/v1/dashboard/stats
func (h *ManageDashboardHandler) Stats(c *gin.Context) {
	stats, err := h.service.Stats(c.Request.Context())
	if err != nil {
		response.Internal(c, "load dashboard stats failed")
		return
	}
	response.OK(c, stats)
}