package model

const (
	TgBotStatusDisabled int8 = 0
	TgBotStatusEnabled  int8 = 1
)

const (
	TgBotWebhookStatusPending   int8 = 0 // 待设置
	TgBotWebhookStatusSuccess   int8 = 1 // 设置成功
	TgBotWebhookStatusFailed    int8 = 2 // 设置失败
	TgBotWebhookStatusCancelled int8 = 3 // 取消设置
)

// TgBot TG Bot 配置。
// BotToken 在库中是 utils.Encrypt 后的密文，仓储读出后解密为明文。JSON 不输出该字段。
type TgBot struct {
	BaseModel
	SecretToken string `json:"secret_token" db:"secret_token"`
	Name        string `json:"name" db:"name"`
	BotToken    string `json:"-" db:"bot_token"`
	RelayURL    string `json:"relay_url" db:"relay_url"`
	Remark        string `json:"remark" db:"remark"`
	Status        int8   `json:"status" db:"status"`
	WebhookStatus int8   `json:"webhook_status" db:"webhook_status"`
	AppID         string `json:"app_id,omitempty" db:"app_id"`
}

func (b *TgBot) IsEnabled() bool {
	return b != nil && b.Status == TgBotStatusEnabled
}

// TgBotListRow 管理端 Bot 列表项（含解密后的 bot_token）。
type TgBotListRow struct {
	BaseModel
	SecretToken   string `json:"secret_token"`
	Name          string `json:"name"`
	BotToken      string `json:"bot_token"`
	RelayURL      string `json:"relay_url"`
	Remark        string `json:"remark"`
	Status        int8   `json:"status"`
	WebhookStatus int8   `json:"webhook_status"`
	AppID         string `json:"app_id,omitempty"`
}

func TgBotToListRow(bot *TgBot) TgBotListRow {
	if bot == nil {
		return TgBotListRow{}
	}
	return TgBotListRow{
		BaseModel:     bot.BaseModel,
		SecretToken:   bot.SecretToken,
		Name:          bot.Name,
		BotToken:      bot.BotToken,
		RelayURL:      bot.RelayURL,
		Remark:        bot.Remark,
		Status:        bot.Status,
		WebhookStatus: bot.WebhookStatus,
		AppID:         bot.AppID,
	}
}

func TgBotsToListRows(bots []TgBot) []TgBotListRow {
	rows := make([]TgBotListRow, len(bots))
	for i := range bots {
		rows[i] = TgBotToListRow(&bots[i])
	}
	return rows
}

// TgBotDetail 管理端 Bot 详情 JSON（含解密后的 bot_token、完整 webhook_url）。
type TgBotDetail struct {
	BaseModel
	SecretToken   string `json:"secret_token"`
	Name          string `json:"name"`
	BotToken      string `json:"bot_token"`
	RelayURL      string `json:"relay_url"`
	Remark        string `json:"remark"`
	Status        int8   `json:"status"`
	WebhookStatus int8   `json:"webhook_status"`
	WebhookURL    string `json:"webhook_url"`
	AppID         string `json:"app_id,omitempty"`
}

// TgBotOpenDetail 对外 Bot 详情（含解密后的 bot_token）。
type TgBotOpenDetail struct {
	BaseModel
	SecretToken   string `json:"secret_token"`
	Name          string `json:"name"`
	BotToken      string `json:"bot_token"`
	RelayURL      string `json:"relay_url"`
	Remark        string `json:"remark"`
	Status        int8   `json:"status"`
	WebhookStatus int8   `json:"webhook_status"`
	WebhookURL    string `json:"webhook_url"`
	AppID         string `json:"app_id,omitempty"`
}

// TgBotOpenListItem 对外 Bot 列表项（含 bot_token，不含 webhook_url）。
type TgBotOpenListItem struct {
	BaseModel
	SecretToken   string `json:"secret_token"`
	Name          string `json:"name"`
	BotToken      string `json:"bot_token"`
	RelayURL      string `json:"relay_url"`
	Remark        string `json:"remark"`
	Status        int8   `json:"status"`
	WebhookStatus int8   `json:"webhook_status"`
	AppID         string `json:"app_id,omitempty"`
}

func TgBotToOpenListItem(bot *TgBot) TgBotOpenListItem {
	if bot == nil {
		return TgBotOpenListItem{}
	}
	return TgBotOpenListItem{
		BaseModel:     bot.BaseModel,
		SecretToken:   bot.SecretToken,
		Name:          bot.Name,
		BotToken:      bot.BotToken,
		RelayURL:      bot.RelayURL,
		Remark:        bot.Remark,
		Status:        bot.Status,
		WebhookStatus: bot.WebhookStatus,
		AppID:         bot.AppID,
	}
}

func TgBotsToOpenListItems(bots []TgBot) []TgBotOpenListItem {
	rows := make([]TgBotOpenListItem, len(bots))
	for i := range bots {
		rows[i] = TgBotToOpenListItem(&bots[i])
	}
	return rows
}

func TgBotToOpenDetail(bot *TgBot, webhookURL string) *TgBotOpenDetail {
	if bot == nil {
		return nil
	}
	return &TgBotOpenDetail{
		BaseModel:     bot.BaseModel,
		SecretToken:   bot.SecretToken,
		Name:          bot.Name,
		BotToken:      bot.BotToken,
		RelayURL:      bot.RelayURL,
		Remark:        bot.Remark,
		Status:        bot.Status,
		WebhookStatus: bot.WebhookStatus,
		WebhookURL:    webhookURL,
		AppID:         bot.AppID,
	}
}

func TgBotToDetail(bot *TgBot, webhookURL string) *TgBotDetail {
	if bot == nil {
		return nil
	}
	return &TgBotDetail{
		BaseModel:     bot.BaseModel,
		SecretToken:   bot.SecretToken,
		Name:          bot.Name,
		BotToken:      bot.BotToken,
		RelayURL:      bot.RelayURL,
		Remark:        bot.Remark,
		Status:        bot.Status,
		WebhookStatus: bot.WebhookStatus,
		WebhookURL:    webhookURL,
		AppID:         bot.AppID,
	}
}
