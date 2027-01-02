package middleware

import (
	"tg-bot-relay/internal/model"

	"github.com/gin-gonic/gin"
)

// AppFromContext 返回 AppSignAuth 写入的接入应用。
func AppFromContext(c *gin.Context) (*model.App, bool) {
	raw, ok := c.Get(ContextApp)
	if !ok {
		return nil, false
	}
	app, ok := raw.(*model.App)
	if !ok || app == nil {
		return nil, false
	}
	return app, true
}