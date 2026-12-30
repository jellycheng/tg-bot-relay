package middleware

import (
	"errors"
	"strings"

	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

const (
	// ContextAdminID 是管理端登录账号 ID。
	ContextAdminID = "admin_id"
	// ContextAdmin 是管理端登录账号。
	ContextAdmin = "admin"
	// ContextToken 是当前请求的管理端登录 token。
	ContextToken = "token"
)

// ManageAuth 校验管理端登录 token。未登录或 token 无效时中止请求。
func ManageAuth(svc *service.AdminAccountService) gin.HandlerFunc {
	return func(c *gin.Context) {
		token := manageToken(c)
		account, err := svc.AuthByToken(c.Request.Context(), token)
		if err != nil {
			if errors.Is(err, service.ErrAdminUnauthorized) {
				response.Unauthorized(c, "unauthorized")
				c.Abort()
				return
			}
			response.Internal(c, "auth failed")
			c.Abort()
			return
		}
		c.Set(ContextAdminID, account.ID)
		c.Set(ContextAdmin, account)
		c.Set(ContextToken, token)
		c.Next()
	}
}

func manageToken(c *gin.Context) string {
	header := strings.TrimSpace(c.GetHeader("Authorization"))
	if header != "" {
		scheme, token, ok := strings.Cut(header, " ")
		if ok && strings.EqualFold(scheme, "Bearer") {
			return strings.TrimSpace(token)
		}
	}
	return strings.TrimSpace(c.GetHeader("token"))
}
