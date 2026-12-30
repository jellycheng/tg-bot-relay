package db

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/gocraft/dbr/v2"
)

// Config 连接池配置。pkg 自包含，不依赖 internal/config。
type Config struct {
	DSN             string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
	ConnMaxIdleTime time.Duration
	LogSQL          bool
}

var (
	mu   sync.RWMutex
	conn *dbr.Connection
)

// Init 初始化 dbr 连接。
func Init(cfg Config) error {
	mu.Lock()
	defer mu.Unlock()

	if cfg.DSN == "" {
		return fmt.Errorf("db dsn is required")
	}

	var eventReceiver dbr.EventReceiver = &dbr.NullEventReceiver{}
	if cfg.LogSQL {
		eventReceiver = NewSQLLogger()
	}

	c, err := dbr.Open("mysql", cfg.DSN, eventReceiver)
	if err != nil {
		return fmt.Errorf("open db: %w", err)
	}
	if cfg.MaxOpenConns > 0 {
		c.SetMaxOpenConns(cfg.MaxOpenConns)
	}
	if cfg.MaxIdleConns > 0 {
		c.SetMaxIdleConns(cfg.MaxIdleConns)
	}
	if cfg.ConnMaxLifetime > 0 {
		c.SetConnMaxLifetime(cfg.ConnMaxLifetime)
	}
	if cfg.ConnMaxIdleTime > 0 {
		c.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)
	}
	if err := c.Ping(); err != nil {
		_ = c.Close()
		return fmt.Errorf("ping db: %w", err)
	}

	if conn != nil {
		_ = conn.Close()
	}
	conn = c
	return nil
}

// Conn 返回底层连接；未初始化时返回 nil。
func Conn() *dbr.Connection {
	mu.RLock()
	defer mu.RUnlock()
	return conn
}

// SQLDB 返回 database/sql.DB，供迁移使用。
func SQLDB() *sql.DB {
	c := Conn()
	if c == nil {
		return nil
	}
	return c.DB
}

// Session 创建一个新的 dbr Session。
func Session() *dbr.Session {
	c := Conn()
	if c == nil {
		return nil
	}
	return c.NewSession(nil)
}

// MustSession 返回 Session，未初始化时 panic。
func MustSession() *dbr.Session {
	s := Session()
	if s == nil {
		panic("db session not initialized")
	}
	return s
}

// Ping 探测数据库连通性。
func Ping(ctx context.Context) error {
	c := Conn()
	if c == nil {
		return fmt.Errorf("db not initialized")
	}
	return c.PingContext(ctx)
}

// Close 关闭数据库连接。
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if conn == nil {
		return nil
	}
	err := conn.Close()
	conn = nil
	return err
}
