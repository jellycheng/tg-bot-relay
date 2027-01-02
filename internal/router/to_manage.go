package router

import (
	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/handler"
	"tg-bot-relay/internal/middleware"
	"tg-bot-relay/internal/service"

	"github.com/gin-gonic/gin"
)

// RegisterToManage 注册管理端路由。
func RegisterToManage(r *gin.Engine, cfg *config.Config) {
	accountService := service.NewAdminAccountService(cfg)
	accountHandler := handler.NewAdminAccountManageHandler(cfg)
	botHandler := handler.NewTgBotManageHandler(cfg)
	dashboardHandler := handler.NewManageDashboardHandler(cfg)
	messageHandler := handler.NewManageMessageHandler()
	appHandler := handler.NewManageAppHandler(cfg)
	manage := r.Group("/api/manage/v1")
	manage.Use(middleware.ManageUIRequired(cfg))
	{
		manage.POST("/login", accountHandler.Login)

		auth := manage.Group("")
		auth.Use(middleware.ManageAuth(accountService))
		{
			auth.POST("/logout", accountHandler.Logout)
			auth.POST("/admins/me", accountHandler.Me)
			auth.POST("/dashboard/stats", dashboardHandler.Stats)
			auth.POST("/admins", accountHandler.List)
			auth.POST("/admins/detail", accountHandler.Detail)
			auth.POST("/admins/create", accountHandler.Create)
			auth.POST("/admins/status", accountHandler.SetStatus)
			auth.POST("/admins/name/change", accountHandler.ChangeName)
			auth.POST("/admins/password/change", accountHandler.ChangePassword)
			auth.POST("/admins/password/reset", accountHandler.ResetPassword)
			auth.POST("/bots", botHandler.Create)
			auth.POST("/bots/detail", botHandler.Detail)
			auth.POST("/bots/update", botHandler.Update)
			auth.POST("/bots/list", botHandler.List)
			auth.POST("/bots/status", botHandler.SetStatus)
			auth.POST("/bots/webhook", botHandler.SetWebhook)
			auth.POST("/bots/webhook/delete", botHandler.DeleteWebhook)
			auth.POST("/messages/list", messageHandler.List)
			auth.POST("/messages/detail", messageHandler.Detail)
			auth.POST("/apps", appHandler.Create)
			auth.POST("/apps/detail", appHandler.Detail)
			auth.POST("/apps/update", appHandler.Update)
			auth.POST("/apps/list", appHandler.List)
			auth.POST("/apps/simple-list", appHandler.SimpleList)
			auth.POST("/apps/status", appHandler.SetStatus)
		}
	}
}
