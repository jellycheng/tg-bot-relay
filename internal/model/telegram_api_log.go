package model

const (
	TelegramAPILogFailed  int8 = 0
	TelegramAPILogSuccess int8 = 1
)

// TelegramAPILog 调用 Telegram API 的请求响应日志。
type TelegramAPILog struct {
	BaseModel
	BotID          uint64 `json:"bot_id" db:"bot_id"`
	APIMethod      string `json:"api_method" db:"api_method"`
	RequestParams  string `json:"request_params" db:"request_params"`
	ResponseResult string `json:"response_result" db:"response_result"`
	Success        int8   `json:"success" db:"success"`
	ErrorMessage   string `json:"error_message" db:"error_message"`
}
