package thirdparty

import (
	"net/http"
	"strings"
	"time"

	"tg-bot-relay/pkg/utils"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

const telegramRequestTimeout = 10 * time.Second

// APICall 一次 tgbotapi 调用的参数和返回结果。
type APICall struct {
	Method         string
	RequestParams  string
	ResponseResult string
	Success        bool
	ErrorMessage   string
}

// SetTelegramWebhook 调用 Telegram setWebhook，并带上 secret_token。
// 返回值记录传给 tgbotapi 的参数和方法返回结果。
func SetTelegramWebhook(botToken, webhookURL, secretToken string) (APICall, error) {
	return setTelegramWebhook(tgbotapi.APIEndpoint, botToken, webhookURL, secretToken)
}

func setTelegramWebhook(apiEndpoint, botToken, webhookURL, secretToken string) (APICall, error) {
	if _, err := tgbotapi.NewWebhook(webhookURL); err != nil {
		return APICall{}, err
	}

	params := tgbotapi.Params{
		"url":          webhookURL,
		"secret_token": secretToken,
	}
	call := APICall{
		Method:        "setWebhook",
		RequestParams: utils.ToJson(redactParams(params)),
	}

	client := &http.Client{Timeout: telegramRequestTimeout}
	bot, err := tgbotapi.NewBotAPIWithClient(botToken, apiEndpoint, client)
	if err != nil {
		call.ErrorMessage = redactToken(err.Error(), botToken)
		return call, err
	}

	resp, err := bot.MakeRequest("setWebhook", params)
	if resp != nil {
		call.ResponseResult = redactToken(utils.ToJson(resp), botToken)
	}
	if err != nil {
		call.ErrorMessage = redactToken(err.Error(), botToken)
		return call, err
	}
	call.Success = true
	return call, nil
}

func redactParams(params tgbotapi.Params) map[string]string {
	copied := make(map[string]string, len(params))
	for key, value := range params {
		if key == "secret_token" {
			copied[key] = "***"
			continue
		}
		copied[key] = value
	}
	return copied
}

func redactToken(value, botToken string) string {
	if value == "" || botToken == "" {
		return value
	}
	return strings.ReplaceAll(value, botToken, "***")
}
