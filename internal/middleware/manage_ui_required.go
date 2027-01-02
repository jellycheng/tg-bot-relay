package middleware

import (
	"tg-bot-relay/internal/config"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

const manageUIDisabledMsg = "请先开启管理端前端功能"

// ManageUIRequired 管理端接口仅在开启 /manage 静态前端时可用。
func ManageUIRequired(cfg *config.Config) gin.HandlerFunc {
	return func(c *gin.Context) {
		if cfg != nil && cfg.ManageUIEnabled() {
			c.Next()
			return
		}
		response.Forbidden(c, manageUIDisabledMsg)
		c.Abort()
	}
}