package router

import (
	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/handler"

	"github.com/gin-gonic/gin"
)

// RegisterToC 注册 C 端路由。
func RegisterToC(r *gin.Engine, cfg *config.Config) {
	webhookHandler := handler.NewTgWebhookHandler(cfg)
	r.POST("/tgwebhook/:name", webhookHandler.Receive)

	_ = r.Group("/api/v1")
	{
		// 业务路由后续补充
	}
}
