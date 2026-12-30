package model

const (
	AdminAccountStatusDisabled int8 = 0
	AdminAccountStatusEnabled  int8 = 1

	AdminAccountNotSuperAdmin int8 = 0
	AdminAccountSuperAdmin    int8 = 1
)

// AdminAccount 管理端账号。
type AdminAccount struct {
	BaseModel
	Username     string `json:"username" db:"username"`
	Password     string `json:"-" db:"password"`
	Name         string `json:"name" db:"name"`
	Status       int8   `json:"status" db:"status"`
	IsSuperAdmin int8   `json:"is_super_admin" db:"is_super_admin"`
}

func (a *AdminAccount) IsEnabled() bool {
	return a != nil && a.Status == AdminAccountStatusEnabled
}

func (a *AdminAccount) IsSuper() bool {
	return a != nil && a.IsSuperAdmin == AdminAccountSuperAdmin
}
