package middleware

import (
	"fmt"
	"runtime/debug"

	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

// Recovery 捕获 panic 并返回统一错误响应。
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error("panic recovered",
					"err", fmt.Sprint(rec),
					"stack", string(debug.Stack()),
					"path", c.Request.URL.Path,
				)
				response.Internal(c, "内部服务器错误")
				c.Abort()
			}
		}()
		c.Next()
	}
}
