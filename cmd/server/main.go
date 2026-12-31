package main

import (
	"context"
	"flag"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"tg-bot-relay/internal/config"
	"tg-bot-relay/internal/middleware"
	"tg-bot-relay/internal/migration"
	"tg-bot-relay/internal/router"
	"tg-bot-relay/internal/service"
	"tg-bot-relay/pkg/db"
	"tg-bot-relay/pkg/logger"
	"tg-bot-relay/pkg/redis"
	"tg-bot-relay/pkg/tz"

	"github.com/gin-gonic/gin"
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

	account, created, err := service.NewAdminAccountService(cfg).EnsureSuperAdmin(
		context.Background(),
		cfg.Admin.SuperUsername,
		cfg.Admin.SuperPassword,
	)
	if err != nil {
		logger.Error("ensure super admin failed", "err", err)
	} else if created {
		logger.Info("super admin created", "username", account.Username)
	} else {
		logger.Info("super admin already exists", "username", account.Username)
	}

	gin.SetMode(cfg.App.Mode)

	engine := gin.New()
	engine.Use(
		middleware.Recovery(),
		middleware.Logger(),
		middleware.CORS(cfg.App.CORSOrigins...),
	)
	router.Register(engine, cfg)

	srv := &http.Server{
		Addr:              cfg.App.Addr(),
		Handler:           engine,
		ReadHeaderTimeout: 5 * time.Second,
	}

	go func() {
		logger.Info("http server starting", "addr", cfg.App.Addr())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("http server failed", "err", err)
			os.Exit(1)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("http server shutting down")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Error("http server shutdown", "err", err)
	}
	logger.Info("http server exited")
}
