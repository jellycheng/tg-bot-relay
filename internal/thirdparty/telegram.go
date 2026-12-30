package thirdparty

import (
	"fmt"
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
func SetTelegramWebhook(botToken, webhookURL, secretToken string) (APICall, error) {
	if _, err := tgbotapi.NewWebhook(webhookURL); err != nil {
		return APICall{Method: "setWebhook"}, err
	}
	params := tgbotapi.Params{
		"url":          webhookURL,
		"secret_token": secretToken,
	}
	return invokeTelegram(tgbotapi.APIEndpoint, botToken, "setWebhook", params)
}

// DeleteTelegramWebhook 调用 Telegram deleteWebhook。
func DeleteTelegramWebhook(botToken string) (APICall, error) {
	return invokeTelegram(tgbotapi.APIEndpoint, botToken, "deleteWebhook", nil)
}

func invokeTelegram(apiEndpoint, botToken, method string, params tgbotapi.Params) (APICall, error) {
	call := APICall{Method: method}
	if params != nil {
		call.RequestParams = utils.ToJson(redactParams(params))
	} else {
		call.RequestParams = "{}"
	}

	client := &http.Client{Timeout: telegramRequestTimeout}
	bot, err := tgbotapi.NewBotAPIWithClient(botToken, apiEndpoint, client)
	if err != nil {
		call.ErrorMessage = redactToken(err.Error(), botToken)
		return call, err
	}

	resp, err := bot.MakeRequest(method, params)
	if resp != nil {
		call.ResponseResult = redactToken(utils.ToJson(resp), botToken)
		call.Success = resp.Ok
		if !resp.Ok {
			call.ErrorMessage = strings.TrimSpace(resp.Description)
			if resp.ErrorCode != 0 && call.ErrorMessage == "" {
				call.ErrorMessage = fmt.Sprintf("telegram error_code %d", resp.ErrorCode)
			}
		}
	}
	if err != nil {
		if call.ErrorMessage == "" {
			call.ErrorMessage = redactToken(err.Error(), botToken)
		}
		return call, err
	}
	if !call.Success {
		if call.ErrorMessage == "" {
			call.ErrorMessage = fmt.Sprintf("telegram %s returned ok=false", method)
		}
		return call, fmt.Errorf("%s", call.ErrorMessage)
	}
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