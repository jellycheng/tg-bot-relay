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

// Me POST /api/manage/v1/admins/me
func (h *AdminAccountManageHandler) Me(c *gin.Context) {
	account, ok := adminAccountFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	response.OK(c, account)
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

type adminDetailRequest struct {
	ID uint64 `json:"id"`
}

// Detail POST /api/manage/v1/admins/detail
func (h *AdminAccountManageHandler) Detail(c *gin.Context) {
	var req adminDetailRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	account, err := h.service.GetDetail(c.Request.Context(), req.ID)
	if err != nil {
		writeAdminAccountError(c, err, "get admin detail failed")
		return
	}
	response.OK(c, account)
}

type adminCreateRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
}

// Create POST /api/manage/v1/admins/create
func (h *AdminAccountManageHandler) Create(c *gin.Context) {
	operator, ok := adminAccountFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req adminCreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	account, err := h.service.CreateBySuper(c.Request.Context(), operator, req.Username, req.Password, req.Name)
	if err != nil {
		writeAdminAccountError(c, err, "create admin failed")
		return
	}
	response.OK(c, account)
}

type adminStatusRequest struct {
	ID     uint64 `json:"id"`
	Status *int8  `json:"status"`
}

// SetStatus POST /api/manage/v1/admins/status
func (h *AdminAccountManageHandler) SetStatus(c *gin.Context) {
	operatorID, ok := adminIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req adminStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}
	if req.Status == nil {
		response.BadRequest(c, "status is required")
		return
	}

	account, err := h.service.SetStatus(c.Request.Context(), operatorID, req.ID, *req.Status)
	if err != nil {
		writeAdminAccountError(c, err, "update admin status failed")
		return
	}
	response.OK(c, account)
}

func adminAccountFromContext(c *gin.Context) (*model.AdminAccount, bool) {
	v, ok := c.Get(middleware.ContextAdmin)
	if !ok {
		return nil, false
	}
	account, ok := v.(*model.AdminAccount)
	if !ok || account == nil {
		return nil, false
	}
	return account, true
}

func adminIDFromContext(c *gin.Context) (uint64, bool) {
	v, ok := c.Get(middleware.ContextAdminID)
	if !ok {
		return 0, false
	}
	id, ok := v.(uint64)
	return id, ok && id > 0
}

type adminChangeNameRequest struct {
	Name string `json:"name"`
}

// ChangeName POST /api/manage/v1/admins/name/change
func (h *AdminAccountManageHandler) ChangeName(c *gin.Context) {
	operatorID, ok := adminIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req adminChangeNameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	account, err := h.service.ChangeOwnName(c.Request.Context(), operatorID, req.Name)
	if err != nil {
		writeAdminAccountError(c, err, "change name failed")
		return
	}
	response.OK(c, account)
}

type adminChangePasswordRequest struct {
	OldPassword string `json:"old_password"`
	NewPassword string `json:"new_password"`
}

// ChangePassword POST /api/manage/v1/admins/password/change
func (h *AdminAccountManageHandler) ChangePassword(c *gin.Context) {
	operatorID, ok := adminIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}
	token, _ := c.Get(middleware.ContextToken)
	currentToken, _ := token.(string)

	var req adminChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	if err := h.service.ChangeOwnPassword(c.Request.Context(), operatorID, currentToken, req.OldPassword, req.NewPassword); err != nil {
		writeAdminAccountError(c, err, "change password failed")
		return
	}
	response.OK(c, gin.H{})
}

type adminResetPasswordRequest struct {
	ID          uint64 `json:"id"`
	NewPassword string `json:"new_password"`
}

// ResetPassword POST /api/manage/v1/admins/password/reset
func (h *AdminAccountManageHandler) ResetPassword(c *gin.Context) {
	operatorID, ok := adminIDFromContext(c)
	if !ok {
		response.Unauthorized(c, "unauthorized")
		return
	}

	var req adminResetPasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid request")
		return
	}

	account, err := h.service.ResetPasswordBySuper(c.Request.Context(), operatorID, req.ID, req.NewPassword)
	if err != nil {
		writeAdminAccountError(c, err, "reset password failed")
		return
	}
	response.OK(c, account)
}

func writeAdminAccountError(c *gin.Context, err error, fallback string) {
	switch {
	case errors.Is(err, service.ErrAdminAccountParam):
		response.BadRequest(c, err.Error())
	case errors.Is(err, service.ErrAdminUsernameTaken):
		response.BadRequest(c, "username already exists")
	case errors.Is(err, service.ErrAdminAccountNotFound):
		response.NotFound(c, "admin not found")
	case errors.Is(err, service.ErrAdminSuperProtected):
		response.BadRequest(c, "super admin cannot be modified")
	case errors.Is(err, service.ErrAdminSelfStatus):
		response.BadRequest(c, "cannot change own account status")
	case errors.Is(err, service.ErrAdminSuperAdminNeeded):
		response.Forbidden(c, "super admin required")
	case errors.Is(err, service.ErrAdminUnauthorized):
		response.Unauthorized(c, "unauthorized")
	case errors.Is(err, service.ErrAdminOldPassword):
		response.BadRequest(c, "invalid old password")
	case errors.Is(err, service.ErrAdminPasswordParam):
		response.BadRequest(c, err.Error())
	default:
		response.Internal(c, fallback)
	}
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
