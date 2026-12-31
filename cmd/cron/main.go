package main

import (
	"flag"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/migration"
	"tg-bot-relay/pkg/db"
	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/redis"
	"tg-bot-relay/pkg/tz"
)

func main() {
	cfgPath := flag.String("config", "", "config file path")
	flag.Parse()

	if err := tz.Init(); err != nil {
		panic("init timezone: " + err.Error())
	}

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		logger.Error("load config", "err", err)
		os.Exit(1)
	}
	if err := logger.Init(cfg.Log); err != nil {
		logger.Error("init logger", "err", err)
		os.Exit(1)
	}
	defer logger.Close()

	if err := migration.EnsureDatabase(cfg.Database); err != nil {
		logger.Error("ensure database", "err", err)
		os.Exit(1)
	}
	if err := db.Init(cfg.Database.PoolConfig()); err != nil {
		logger.Error("init db", "err", err)
		os.Exit(1)
	}
	defer db.Close()

	if err := redis.Init(cfg.Redis.ClientConfig()); err != nil {
		logger.Error("init redis", "err", err)
		os.Exit(1)
	}
	defer redis.Close()

	if err := migration.Up(db.SQLDB()); err != nil {
		logger.Error("run migrations", "err", err)
		os.Exit(1)
	}

	logger.Info("cron service started")
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	for {
		select {
		case <-ticker.C:
			logger.Info("cron heartbeat")
		case <-quit:
			logger.Info("cron service exited")
			return
		}
	}
}
