package model

// Message 消息模型。
type Message struct {
	BaseModel
	BatchNo string `json:"batch_no" db:"batch_no"`
	Title   string `json:"title" db:"title"`
	Content string `json:"content" db:"content"`
	Status  int8   `json:"status" db:"status"`
}
