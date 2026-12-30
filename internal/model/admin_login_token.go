package model

import "time"

const (
	AdminLoginTokenStatusInvalid int8 = 0
	AdminLoginTokenStatusValid   int8 = 1
)

// AdminLoginToken 管理端登录 token。
type AdminLoginToken struct {
	BaseModel
	AdminID   uint64     `json:"admin_id" db:"admin_id"`
	Token     string     `json:"token" db:"token"`
	ExpiresAt *time.Time `json:"expires_at" db:"expires_at"` // nil 表示不过期
	Status    int8       `json:"status" db:"status"`
}

func (t *AdminLoginToken) IsValid(now time.Time) bool {
	if t == nil || t.Status != AdminLoginTokenStatusValid {
		return false
	}
	if t.ExpiresAt == nil {
		return true
	}
	return t.ExpiresAt.After(now)
}
