package handler

import (
	"errors"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"

	"github.com/gin-gonic/gin"
)

// ManageAppHandler 管理端外部接入应用控制器。
type ManageAppHandler struct {
	service *service.AppService
}

func NewManageAppHandler(cfg *config.Config) *ManageAppHandler {
	return &ManageAppHandler{service: service.NewAppService(cfg)}
}

type appCreateRequest struct {
	AppName string `json:"app_name"`
}

type appUpdateRequest struct {
	ID      uint64 `json:"id"`
	AppName string `json:"app_name"`
}

type appDetailRequest struct {
	ID uint64 `json:"id"`
}

type appListRequest struct {
	Page     int    `json:"page"`
	PageSize int    `json:"page_size"`
	ID       uint64 `json:"id"`
	AppName  string `json:"app_name"`
	AppID    string `json:"app_id"`
	Status   *int8  `json:"status"`
}

type appStatusRequest struct {
	ID     uint64 `json:"id"`
	Status *int8  `json:"status"`
}

// Create POST /api/manage/v1/apps
func (h *ManageAppHandler) Create(c *gin.Context) {
	var req appCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	app, err := h.service.Create(c.Request.Context(), req.AppName)
	if err != nil {
		writeAppError(c, err, "create app failed")
		return
	}
	response.OK(c, model.AppToDetail(app))
}

// Update POST /api/manage/v1/apps/update
func (h *ManageAppHandler) Update(c *gin.Context) {
	var req appUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	app, err := h.service.UpdateAppName(c.Request.Context(), req.ID, req.AppName)
	if err != nil {
		writeAppError(c, err, "update app failed")
		return
	}
	response.OK(c, model.AppToDetail(app))
}

// Detail POST /api/manage/v1/apps/detail
func (h *ManageAppHandler) Detail(c *gin.Context) {
	var req appDetailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	app, err := h.service.GetDetail(c.Request.Context(), req.ID)
	if err != nil {
		writeAppError(c, err, "get app detail failed")
		return
	}
	response.OK(c, model.AppToDetail(app))
}

// List POST /api/manage/v1/apps/list
func (h *ManageAppHandler) List(c *gin.Context) {
	var req appListRequest
	if err := bindOptionalJSON(c, &req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	filter := repository.AppListFilter{
		ID:      req.ID,
		AppName: req.AppName,
		AppID:   req.AppID,
	}
	if req.Status != nil {
		if *req.Status != model.AppStatusDisabled && *req.Status != model.AppStatusEnabled {
			response.BadRequest(c, "invalid status")
			return
		}
		filter.Status = req.Status
	}
	result, err := h.service.List(c.Request.Context(), filter, req.Page, req.PageSize)
	if err != nil {
		response.Internal(c, "list apps failed")
		return
	}
	response.OK(c, gin.H{
		"list":      model.AppsToListRows(result.List),
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

// SimpleList POST /api/manage/v1/apps/simple-list
func (h *ManageAppHandler) SimpleList(c *gin.Context) {
	list, err := h.service.ListSimple(c.Request.Context())
	if err != nil {
		response.Internal(c, "list apps failed")
		return
	}
	if list == nil {
		list = []model.AppSimpleItem{}
	}
	response.OK(c, gin.H{"list": list})
}

// SetStatus POST /api/manage/v1/apps/status
func (h *ManageAppHandler) SetStatus(c *gin.Context) {
	var req appStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	if req.Status == nil {
		response.BadRequest(c, "status is required")
		return
	}
	app, err := h.service.SetStatus(c.Request.Context(), req.ID, *req.Status)
	if err != nil {
		writeAppError(c, err, "update app status failed")
		return
	}
	response.OK(c, model.AppToDetail(app))
}

func writeAppError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAppParam):
		response.BadRequest(c, err.Error())
	case errors.Is(err, service.ErrAppNotFound):
		response.NotFound(c, "app not found")
	default:
		response.Internal(c, fallback)
	}
}