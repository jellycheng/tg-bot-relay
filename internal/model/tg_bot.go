package model

const (
	TgBotStatusDisabled int8 = 0
	TgBotStatusEnabled  int8 = 1
)

// TgBot TG Bot 配置。
// BotToken 在库中是 utils.Encrypt 后的密文，仓储读出后解密为明文。JSON 不输出该字段。
type TgBot struct {
	BaseModel
	SecretToken string `json:"secret_token" db:"secret_token"`
	Name        string `json:"name" db:"name"`
	BotToken    string `json:"-" db:"bot_token"`
	RelayURL    string `json:"relay_url" db:"relay_url"`
	Remark      string `json:"remark" db:"remark"`
	Status      int8   `json:"status" db:"status"`
}

func (b *TgBot) IsEnabled() bool {
	return b != nil && b.Status == TgBotStatusEnabled
}
