package middleware

import (
	"bytes"
	"io"
	"math"
	"strconv"
	"strings"
	"time"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/pkg/response"
	"tg-bot-relay/pkg/utils"

	"github.com/gin-gonic/gin"
)

const (
	HeaderAppID     = "X-App-Id"
	HeaderTimestamp = "X-Timestamp"
	HeaderSign      = "X-Sign"
	// ContextApp 校验通过后绑定的接入应用。
	ContextApp = "app"
)

const appSignMaxSkew = 5 * time.Minute

// AppSignAuth 校验外部接入签名。payload 为请求体原始字节，算法见 pkg/utils/sign.go。
func AppSignAuth(cfg *config.Config) gin.HandlerFunc {
	secret := ""
	if cfg != nil {
		secret = cfg.Crypto.Secret
	}
	repo := repository.NewAppRepository(secret)

	return func(c *gin.Context) {
		appID := strings.TrimSpace(c.GetHeader(HeaderAppID))
		tsText := strings.TrimSpace(c.GetHeader(HeaderTimestamp))
		sign := strings.TrimSpace(c.GetHeader(HeaderSign))
		if appID == "" || tsText == "" || sign == "" {
			response.Unauthorized(c, "missing X-App-Id, X-Timestamp or X-Sign")
			c.Abort()
			return
		}

		timestamp, err := strconv.ParseInt(tsText, 10, 64)
		if err != nil {
			response.BadRequest(c, "invalid X-Timestamp")
			c.Abort()
			return
		}
		if skew := time.Duration(math.Abs(float64(time.Now().Unix()-timestamp))) * time.Second; skew > appSignMaxSkew {
			response.Unauthorized(c, "timestamp expired")
			c.Abort()
			return
		}

		body, err := io.ReadAll(c.Request.Body)
		if err != nil {
			response.BadRequest(c, "read body failed")
			c.Abort()
			return
		}
		c.Request.Body = io.NopCloser(bytes.NewBuffer(body))

		app, err := repo.GetByAppID(c.Request.Context(), appID)
		if err != nil {
			response.Internal(c, "auth failed")
			c.Abort()
			return
		}
		if app == nil || !app.IsEnabled() {
			response.Forbidden(c, "app disabled or not found")
			c.Abort()
			return
		}
		if !utils.CheckApiSign(appID, app.AppSecret, timestamp, body, sign) {
			response.Unauthorized(c, "invalid sign")
			c.Abort()
			return
		}

		c.Set(ContextApp, app)
		c.Next()
	}
}