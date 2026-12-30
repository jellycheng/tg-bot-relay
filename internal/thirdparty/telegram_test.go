package thirdparty

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"tg-bot-relay/pkg/utils"
)

func TestSetTelegramWebhookRecordsMethodParamsAndResult(t *testing.T) {
	const botToken = "123456:secret-bot-token"
	const secretToken = "webhook-secret"
	const webhookURL = "https://bot.yourdomain.com/tgwebhook/telegram9"

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/getMe"):
			_, _ = io.WriteString(w, `{"ok":true,"result":{"id":1,"is_bot":true,"first_name":"bot"}}`)
		case strings.HasSuffix(r.URL.Path, "/setWebhook"):
			body, _ := io.ReadAll(r.Body)
			if !strings.Contains(string(body), "secret_token="+secretToken) {
				t.Errorf("setWebhook body = %s", body)
			}
			_, _ = io.WriteString(w, `{"ok":true,"result":true}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	params := map[string]string{"url": webhookURL, "secret_token": secretToken}
	call, err := invokeTelegram(server.URL+"/bot%s/%s", botToken, "setWebhook", params)
	if err != nil {
		t.Fatal(err)
	}
	if call.Method != "setWebhook" || !call.Success {
		t.Fatalf("call = %+v", call)
	}

	var loggedParams map[string]string
	if err := utils.ReadJsonByByte([]byte(call.RequestParams), &loggedParams); err != nil {
		t.Fatal(err)
	}
	if loggedParams["url"] != webhookURL || loggedParams["secret_token"] != "***" {
		t.Fatalf("params = %s", call.RequestParams)
	}
	if strings.Contains(call.RequestParams, secretToken) || strings.Contains(call.ResponseResult, botToken) {
		t.Fatalf("secret leaked: %+v", call)
	}
	if !strings.Contains(call.ResponseResult, `"ok":true`) {
		t.Fatalf("result = %s", call.ResponseResult)
	}
}

func TestInvokeTelegramRejectsOkFalse(t *testing.T) {
	const botToken = "123456:secret-bot-token"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{"ok":false,"error_code":400,"description":"Bad Request: invalid webhook URL"}`)
	}))
	defer server.Close()

	call, err := invokeTelegram(server.URL+"/bot%s/%s", botToken, "setWebhook", map[string]string{"url": "https://example.com"})
	if err == nil {
		t.Fatal("expected error")
	}
	if call.Success {
		t.Fatal("expected call.Success=false")
	}
	if call.ErrorMessage != "Bad Request: invalid webhook URL" {
		t.Fatalf("error message = %q", call.ErrorMessage)
	}
}
