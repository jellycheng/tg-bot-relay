package handler

import (
	"net/http"
	"os"

	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

const (
	openAPIFile       = "openapidocs/openapi.yaml"
	openAPIManageFile = "openapidocs/openapi_manage.yaml"
	openAPIDocsFile   = "openapidocs/docs.html"
)

// OpenAPIHandler 提供 OpenAPI 文档和接口文档页面。
type OpenAPIHandler struct{}

func NewOpenAPIHandler() *OpenAPIHandler {
	return &OpenAPIHandler{}
}

// Serve GET /openapi.yaml
func (h *OpenAPIHandler) Serve(c *gin.Context) {
	h.serveYAML(c, openAPIFile, "openapi.yaml not found")
}

// ServeManage GET /openapi_manage.yaml
func (h *OpenAPIHandler) ServeManage(c *gin.Context) {
	h.serveYAML(c, openAPIManageFile, "openapi_manage.yaml not found")
}

// ServeDocs GET /docs
func (h *OpenAPIHandler) ServeDocs(c *gin.Context) {
	data, err := os.ReadFile(openAPIDocsFile)
	if err != nil {
		logger.Error("read openapi docs page", "path", openAPIDocsFile, "err", err)
		response.NotFound(c, "docs page not found")
		return
	}
	c.Data(http.StatusOK, "text/html; charset=utf-8", data)
}

// RedirectDocs GET /docs/。转到 /docs，保证页面里的相对文档地址仍指向站点根路径。
func (h *OpenAPIHandler) RedirectDocs(c *gin.Context) {
	c.Redirect(http.StatusFound, "/docs")
}

func (h *OpenAPIHandler) serveYAML(c *gin.Context, path, missingMsg string) {
	data, err := os.ReadFile(path)
	if err != nil {
		logger.Error("read openapi file", "path", path, "err", err)
		response.NotFound(c, missingMsg)
		return
	}
	// 用 text/plain 并声明 inline，浏览器直接展示内容，不按附件下载。
	c.Header("Content-Disposition", "inline")
	c.Header("X-Content-Type-Options", "nosniff")
	c.Data(http.StatusOK, "text/plain; charset=utf-8", data)
}
