package router

import (
	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/handler"
	"tg-bot-relay/internal/middleware"

	"github.com/gin-gonic/gin"
)

// RegisterToC 注册 C 端路由。
func RegisterToC(r *gin.Engine, cfg *config.Config) {
	webhookHandler := handler.NewTgWebhookHandler(cfg)
	r.POST("/tgwebhook/:name", webhookHandler.Receive)

	openBotHandler := handler.NewOpenBotHandler(cfg)
	api := r.Group("/api/v1")
	api.Use(middleware.AppSignAuth(cfg))
	{
		api.POST("/bots", openBotHandler.Create)
		api.POST("/bots/detail", openBotHandler.Detail)
		api.POST("/bots/update", openBotHandler.Update)
		api.POST("/bots/list", openBotHandler.List)
		api.POST("/bots/status", openBotHandler.SetStatus)
		api.POST("/bots/webhook", openBotHandler.SetWebhook)
		api.POST("/bots/webhook/delete", openBotHandler.DeleteWebhook)
	}
}
