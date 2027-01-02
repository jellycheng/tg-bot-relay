package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

const manageUIDistDir = "manage/dist"

// ManageUIHandler 在 /manage 提供 manage/dist 静态资源（SPA）。
type ManageUIHandler struct {
	root string
}

func NewManageUIHandler() *ManageUIHandler {
	return &ManageUIHandler{root: manageUIDistDir}
}

// Register 注册 /manage 与 /manage/* 路由。
func (h *ManageUIHandler) Register(r gin.IRoutes) {
	r.GET("/manage", h.serveIndex)
	r.GET("/manage/*filepath", h.serve)
}

func (h *ManageUIHandler) serveIndex(c *gin.Context) {
	h.serveNamed(c, "index.html")
}

func (h *ManageUIHandler) serve(c *gin.Context) {
	rel := strings.TrimPrefix(c.Param("filepath"), "/")
	if rel == "" {
		if c.Request.URL.Path == "/manage/" {
			h.RedirectManageTrailingSlash(c)
			return
		}
		h.serveIndex(c)
		return
	}
	path, ok := h.resolveUnderRoot(rel)
	if !ok {
		response.NotFound(c, "not found")
		return
	}
	st, err := os.Stat(path)
	if err == nil && !st.IsDir() {
		c.File(path)
		return
	}
	h.serveIndex(c)
}

func (h *ManageUIHandler) serveNamed(c *gin.Context, name string) {
	path, ok := h.resolveUnderRoot(name)
	if !ok {
		response.NotFound(c, "manage ui not found")
		return
	}
	if _, err := os.Stat(path); err != nil {
		logger.Error("read manage ui", "path", path, "err", err)
		response.NotFound(c, "manage ui not found")
		return
	}
	c.File(path)
}

func (h *ManageUIHandler) resolveUnderRoot(rel string) (string, bool) {
	rootAbs, err := filepath.Abs(h.root)
	if err != nil {
		return "", false
	}
	clean := filepath.Clean(filepath.Join("/", rel))
	clean = strings.TrimPrefix(clean, string(filepath.Separator))
	target := filepath.Join(rootAbs, clean)
	target = filepath.Clean(target)
	if target != rootAbs && !strings.HasPrefix(target, rootAbs+string(os.PathSeparator)) {
		return "", false
	}
	return target, true
}

// RedirectManageTrailingSlash GET /manage/ 时转到 /manage，与文档页 /docs/ 行为一致。
func (h *ManageUIHandler) RedirectManageTrailingSlash(c *gin.Context) {
	c.Redirect(http.StatusFound, "/manage")
}