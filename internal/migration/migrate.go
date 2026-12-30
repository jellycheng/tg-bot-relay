package migration

import (
	"database/sql"
	"fmt"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/pkg/logger"

	_ "github.com/go-sql-driver/mysql"
	"github.com/rubenv/sql-migrate"
)

// EnsureDatabase 在目标库不存在时创建它。
func EnsureDatabase(cfg config.DatabaseConfig) error {
	if cfg.DBName == "" {
		return fmt.Errorf("database name is required")
	}

	db, err := sql.Open("mysql", cfg.ServerDSN())
	if err != nil {
		return fmt.Errorf("open mysql server: %w", err)
	}
	defer db.Close()

	if err := db.Ping(); err != nil {
		return fmt.Errorf("ping mysql server: %w", err)
	}

	stmt := fmt.Sprintf("CREATE DATABASE IF NOT EXISTS `%s` DEFAULT CHARACTER SET utf8mb4 COLLATE utf8mb4_0900_ai_ci", cfg.DBName)
	if _, err := db.Exec(stmt); err != nil {
		return fmt.Errorf("create database: %w", err)
	}
	return nil
}

// Up 应用所有未执行的迁移。
func Up(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("database is nil")
	}

	migrations := &migrate.FileMigrationSource{Dir: "migrations"}
	n, err := migrate.Exec(db, "mysql", migrations, migrate.Up)
	if err != nil {
		return fmt.Errorf("migration failed: %w", err)
	}
	if n > 0 {
		logger.Info("applied migrations", "count", n)
	} else {
		logger.Info("no new migrations to apply")
	}
	return nil
}

// Down 回滚最近一次迁移。
func Down(db *sql.DB) error {
	if db == nil {
		return fmt.Errorf("database is nil")
	}

	migrations := &migrate.FileMigrationSource{Dir: "migrations"}
	n, err := migrate.Exec(db, "mysql", migrations, migrate.Down)
	if err != nil {
		return fmt.Errorf("migration rollback failed: %w", err)
	}
	logger.Info("rolled back migrations", "count", n)
	return nil
}
