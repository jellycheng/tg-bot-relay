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
}

func (b *TgBot) IsEnabled() bool {
	return b != nil && b.Status == TgBotStatusEnabled
}
