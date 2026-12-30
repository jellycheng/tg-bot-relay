package model

import "time"

// IllegalRequestLog 非法请求记录。
type IllegalRequestLog struct {
	ID        uint64    `json:"id" db:"id"`
	URL       string    `json:"url" db:"url"`
	Method    string    `json:"method" db:"method"`
	Body      string    `json:"body" db:"body"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}