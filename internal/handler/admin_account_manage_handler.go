package handler

import (
	"errors"
	"io"
	"strconv"
	"strings"
	"time"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/middleware"
	"tg-bot-relay/internal/model"
	"tg-bot-relay/internal/repository"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/response"
	"tg-bot-relay/pkg/utils"

	"github.com/gin-gonic/gin"
)

// AdminAccountManageHandler 管理端账号控制器。
type AdminAccountManageHandler struct {
	cfg     *config.Config
	service *service.AdminAccountService
}

func NewAdminAccountManageHandler(cfg *config.Config) *AdminAccountManageHandler {
	return &AdminAccountManageHandler{
		cfg:     cfg,
		service: service.NewAdminAccountService(cfg),
	}
}

type adminLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

// Login POST /api/manage/v1/login
func (h *AdminAccountManageHandler) Login(c *gin.Context) {
	var req adminLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	result, err := h.service.Login(c.Request.Context(), req.Username, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrAdminLoginParam):
			response.BadRequest(c, "username and password are required")
		case errors.Is(err, service.ErrAdminLoginFailed):
			response.Unauthorized(c, "invalid username or password")
		case errors.Is(err, service.ErrAdminLoginLocked):
			response.Forbidden(c, "account is locked")
		case errors.Is(err, service.ErrAdminLoginDisabled):
			response.Forbidden(c, "account is disabled")
		default:
			response.Internal(c, "login failed")
		}
		return
	}

	response.OK(c, gin.H{
		"token":      result.Token,
		"expires_at": result.ExpiresAt,
		"admin": gin.H{
			"id":             result.Account.ID,
			"username":       result.Account.Username,
			"name":           result.Account.Name,
			"status":         result.Account.Status,
			"is_super_admin": result.Account.IsSuperAdmin,
		},
	})
}

// Logout POST /api/manage/v1/logout
func (h *AdminAccountManageHandler) Logout(c *gin.Context) {
	token, _ := c.Get(middleware.ContextToken)
	tokenText, _ := token.(string)
	if err := h.service.Logout(c.Request.Context(), tokenText); err != nil {
		if errors.Is(err, service.ErrAdminUnauthorized) {
			response.Unauthorized(c, "unauthorized")
			return
		}
		response.Internal(c, "logout failed")
		return
	}
	response.OK(c, gin.H{})
}

const adminListFilterUnlimited int8 = -1

type adminListRequest struct {
	Page             int    `json:"page"`
	PageSize         int    `json:"page_size"`
	Name             string `json:"name"`
	Username         string `json:"username"`
	Status           *int8  `json:"status"`
	IsSuperAdmin     *int8  `json:"is_super_admin"`
	StartTime        string `json:"start_time"`
	EndTime          string `json:"end_time"`
	UpdatedStartTime string `json:"updated_start_time"`
	UpdatedEndTime   string `json:"updated_end_time"`
}

// List POST /api/manage/v1/admins
func (h *AdminAccountManageHandler) List(c *gin.Context) {
	var req adminListRequest
	if err := bindOptionalJSON(c, &req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	filter, err := parseAdminAccountListFilter(req)
	if err != nil {
		response.BadRequest(c, err.Error())
		return
	}
	result, err := h.service.List(c.Request.Context(), filter, req.Page, req.PageSize)
	if err != nil {
		response.Internal(c, "list admins failed")
		return
	}
	response.OK(c, gin.H{
		"list":      result.List,
		"total":     result.Total,
		"page":      result.Page,
		"page_size": result.PageSize,
	})
}

func bindOptionalJSON(c *gin.Context, dst any) error {
	if c.Request.Body == nil {
		return nil
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return err
	}
	if len(strings.TrimSpace(string(body))) == 0 {
		return nil
	}
	return utils.ReadJsonByByte(body, dst)
}

func parseAdminAccountListFilter(req adminListRequest) (repository.AdminAccountListFilter, error) {
	filter := repository.AdminAccountListFilter{
		Name:     req.Name,
		Username: req.Username,
	}
	if req.Status != nil && *req.Status != adminListFilterUnlimited {
		if *req.Status != model.AdminAccountStatusDisabled && *req.Status != model.AdminAccountStatusEnabled {
			return filter, errors.New("invalid status")
		}
		filter.Status = req.Status
	}
	if req.IsSuperAdmin != nil && *req.IsSuperAdmin != adminListFilterUnlimited {
		if *req.IsSuperAdmin != model.AdminAccountNotSuperAdmin && *req.IsSuperAdmin != model.AdminAccountSuperAdmin {
			return filter, errors.New("invalid is_super_admin")
		}
		filter.IsSuperAdmin = req.IsSuperAdmin
	}

	startTime, err := parseListTime(req.StartTime, false)
	if err != nil {
		return filter, errors.New("invalid start_time")
	}
	endTime, err := parseListTime(req.EndTime, true)
	if err != nil {
		return filter, errors.New("invalid end_time")
	}
	if startTime != nil && endTime != nil && startTime.After(*endTime) {
		return filter, errors.New("start_time cannot be after end_time")
	}
	filter.StartTime = startTime
	filter.EndTime = endTime

	updatedStart, err := parseListTime(req.UpdatedStartTime, false)
	if err != nil {
		return filter, errors.New("invalid updated_start_time")
	}
	updatedEnd, err := parseListTime(req.UpdatedEndTime, true)
	if err != nil {
		return filter, errors.New("invalid updated_end_time")
	}
	if updatedStart != nil && updatedEnd != nil && updatedStart.After(*updatedEnd) {
		return filter, errors.New("updated_start_time cannot be after updated_end_time")
	}
	filter.UpdatedStartTime = updatedStart
	filter.UpdatedEndTime = updatedEnd
	return filter, nil
}

func parseListTime(raw string, endOfDay bool) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	if unix, err := strconv.ParseInt(raw, 10, 64); err == nil {
		t := time.Unix(unix, 0)
		return &t, nil
	}
	layouts := []string{
		time.RFC3339,
		"2006-01-02 15:04:05",
		"2006-01-02",
	}
	for _, layout := range layouts {
		t, err := time.ParseInLocation(layout, raw, time.Local)
		if err != nil {
			continue
		}
		if layout == "2006-01-02" && endOfDay {
			t = t.Add(24*time.Hour - time.Second)
		}
		return &t, nil
	}
	return nil, errors.New("invalid time")
}
