package model

const (
	MessageRelayStatusPending int8 = 0 // 待中转
	MessageRelayStatusSuccess int8 = 1 // 中转成功
	MessageRelayStatusFailed  int8 = 2 // 中转失败
)

// Message 校验通过后的 Telegram 回调消息。
type Message struct {
	BaseModel
	BotID          uint64 `json:"bot_id" db:"bot_id"`
	URL            string `json:"url" db:"url"`
	Method         string `json:"method" db:"method"`
	Body           string `json:"body" db:"body"`
	RelayURL       string `json:"relay_url" db:"relay_url"`
	RelayStatus    int8   `json:"relay_status" db:"relay_status"`
	RelayFailCount int `json:"relay_fail_count" db:"relay_fail_count"`
	RelayCount     int `json:"relay_count" db:"relay_count"`
}