package utils

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

func ApiSign(appid, secret string, timestamp int64, payload []byte) string {
	bodySign := Sign4Secret(payload, secret)
	signStr := fmt.Sprintf("%s,%d,%s,%s", appid, timestamp, bodySign, secret)
	return Md5(signStr)
}

func Sign4Secret(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return hex.EncodeToString(h.Sum(nil))
}

func Md5(str string) string {
	h := md5.New()
	h.Write([]byte(str))
	return hex.EncodeToString(h.Sum(nil))
}

func CheckApiSign(appid, secret string, timestamp int64, payload []byte, sign string) bool {
	mySign := ApiSign(appid, secret, timestamp, payload)
	if mySign != sign {
		return false
	}
	return true
}
