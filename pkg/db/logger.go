package db

import (
	"time"

	"tg-bot-relay/pkg/logger"

	"github.com/gocraft/dbr/v2"
)

// SQLLogger 将 dbr SQL 执行事件输出到 slog。
type SQLLogger struct{}

func NewSQLLogger() dbr.EventReceiver {
	return &SQLLogger{}
}

func (l *SQLLogger) Event(eventName string) {}

func (l *SQLLogger) EventKv(eventName string, kvs map[string]string) {}

func (l *SQLLogger) EventErr(eventName string, err error) error {
	logger.Error("dbr event error", "event", eventName, "err", err)
	return err
}

func (l *SQLLogger) EventErrKv(eventName string, err error, kvs map[string]string) error {
	logger.Error("dbr sql error",
		"event", eventName,
		"sql", kvs["sql"],
		"args", kvs["args"],
		"err", err,
	)
	return err
}

func (l *SQLLogger) Timing(eventName string, nanoseconds int64) {}

func (l *SQLLogger) TimingKv(eventName string, nanoseconds int64, kvs map[string]string) {
	logger.Debug("dbr sql",
		"event", eventName,
		"sql", kvs["sql"],
		"args", kvs["args"],
		"cost", time.Duration(nanoseconds).String(),
	)
}
