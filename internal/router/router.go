package router

import (
	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/handler"

	"github.com/gin-gonic/gin"
)

// Register 注册全部路由。公开路由为 /、/health、/healthz、Telegram 回调，以及开启时的文档路由与管理端前端。管理端接口在 /api/manage/v1。
func Register(r *gin.Engine, cfg *config.Config) {
	indexHandler := handler.NewIndexHandler(cfg)
	r.GET("/", indexHandler.Index)
	r.GET("/health", indexHandler.Health)
	r.GET("/healthz", indexHandler.Healthz)
	if cfg.OpenAPIEnabled() {
		openAPIHandler := handler.NewOpenAPIHandler()
		r.GET("/docs", openAPIHandler.ServeDocs)
		r.GET("/docs/", openAPIHandler.RedirectDocs)
		r.GET("/openapi.yaml", openAPIHandler.Serve)
		r.GET("/openapi_manage.yaml", openAPIHandler.ServeManage)
	}
	if cfg.ManageUIEnabled() {
		handler.NewManageUIHandler().Register(r)
	}

	RegisterToC(r, cfg)
	RegisterToManage(r, cfg)
}
