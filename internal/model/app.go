package model

import "tg-bot-relay/pkg/utils"

const (
	AppStatusDisabled int8 = 0 // 停用
	AppStatusEnabled  int8 = 1 // 启用
)

// App 外部接入应用。app_id 用于请求头 X-App-Id；app_secret 用于签名校验。
type App struct {
	BaseModel
	AppName   string `json:"app_name" db:"app_name"`
	AppID     string `json:"app_id" db:"app_id"`
	AppSecret string `json:"-" db:"app_secret"`
	Status    int8   `json:"status" db:"status"`
}

func (a *App) IsEnabled() bool {
	return a != nil && a.Status == AppStatusEnabled
}

// AppListRow 管理端应用列表项（app_secret 为脱敏后的展示值）。
type AppListRow struct {
	BaseModel
	AppName   string `json:"app_name"`
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"`
	Status    int8   `json:"status"`
}

func AppToListRow(app *App) AppListRow {
	if app == nil {
		return AppListRow{}
	}
	return AppListRow{
		BaseModel: app.BaseModel,
		AppName:   app.AppName,
		AppID:     app.AppID,
		AppSecret: utils.MaskSecret(app.AppSecret),
		Status:    app.Status,
	}
}

func AppsToListRows(apps []App) []AppListRow {
	rows := make([]AppListRow, len(apps))
	for i := range apps {
		rows[i] = AppToListRow(&apps[i])
	}
	return rows
}

// AppDetail 管理端应用详情（含解密后的 app_secret）。
type AppDetail struct {
	BaseModel
	AppName   string `json:"app_name"`
	AppID     string `json:"app_id"`
	AppSecret string `json:"app_secret"`
	Status    int8   `json:"status"`
}

// AppSimpleItem 下拉等简易场景（app_id 为接入方标识，与 tg_bot.app_id 一致）。
type AppSimpleItem struct {
	AppID   string `json:"app_id" db:"app_id"`
	AppName string `json:"app_name" db:"app_name"`
	Status  int8   `json:"status" db:"status"`
}

func AppToDetail(app *App) *AppDetail {
	if app == nil {
		return nil
	}
	return &AppDetail{
		BaseModel: app.BaseModel,
		AppName:   app.AppName,
		AppID:     app.AppID,
		AppSecret: app.AppSecret,
		Status:    app.Status,
	}
}