package handler

import (
	"context"
	"net/http"
	"time"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/pkg/db"
	"tg-bot-relay/pkg/redis"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

// IndexHandler 首页控制器。
type IndexHandler struct {
	cfg *config.Config
}

func NewIndexHandler(cfg *config.Config) *IndexHandler {
	return &IndexHandler{cfg: cfg}
}

// Index GET /
func (h *IndexHandler) Index(c *gin.Context) {
	response.OK(c, gin.H{
		"name":    h.cfg.App.Name,
		"version": "1.0.0",
	})
}

// Health GET /health。只表示进程存活，不探测 MySQL 和 Redis。
func (h *IndexHandler) Health(c *gin.Context) {
	response.OK(c, gin.H{
		"status": "up",
	})
}

// Healthz GET /healthz。探测 MySQL 和 Redis。
func (h *IndexHandler) Healthz(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	mysqlStatus := "up"
	redisStatus := "up"
	httpStatus := http.StatusOK
	code := response.CodeSuccess
	msg := "ok"

	if err := db.Ping(ctx); err != nil {
		mysqlStatus = "down"
		httpStatus = http.StatusServiceUnavailable
		code = response.CodeInternalError
		msg = "unhealthy"
	}
	if err := redis.Ping(ctx); err != nil {
		redisStatus = "down"
		httpStatus = http.StatusServiceUnavailable
		code = response.CodeInternalError
		msg = "unhealthy"
	}

	status := "up"
	if httpStatus != http.StatusOK {
		status = "down"
	}

	c.JSON(httpStatus, response.Body{
		Code: code,
		Msg:  msg,
		Data: gin.H{
			"status": status,
			"mysql":  mysqlStatus,
			"redis":  redisStatus,
		},
	})
}
