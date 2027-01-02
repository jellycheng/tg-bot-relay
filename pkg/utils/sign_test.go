package utils

import (
	"encoding/json"
	"testing"
)

func TestCheckApiSign(t *testing.T) {
	appID := "demo-app-id"
	secret := "demo-secret"
	timestamp := int64(1700000000)
	payload := []byte(`{"id":1}`)

	sign := ApiSign(appID, secret, timestamp, payload)
	if !CheckApiSign(appID, secret, timestamp, payload, sign) {
		t.Fatal("sign should match")
	}
	if CheckApiSign(appID, secret, timestamp, payload, "bad") {
		t.Fatal("bad sign should not match")
	}
}

func TestApiSignStableWithJSONMarshal(t *testing.T) {
	body, err := json.Marshal(map[string]uint64{"id": 9})
	if err != nil {
		t.Fatal(err)
	}
	sign := ApiSign("app", "key", 1, body)
	if sign == "" || len(sign) != 32 {
		t.Fatalf("md5 hex len got %q", sign)
	}
}