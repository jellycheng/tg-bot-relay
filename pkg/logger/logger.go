package logger

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// Config 日志初始化配置。
type Config struct {
	Level     string `yaml:"level"`    // debug / info / warn / error
	Format    string `yaml:"format"`   // text / json
	Filename  string `yaml:"filename"` // 非空时同时写入文件
	AddSource bool   `yaml:"add_source"`
}

var (
	mu            sync.RWMutex
	defaultLogger = slog.Default()
	closer        io.Closer
)

// Init 按配置创建 logger，并设为包内默认与 slog 全局默认。
func Init(cfg Config) error {
	out, c, err := resolveWriter(cfg)
	if err != nil {
		return err
	}

	opts := &slog.HandlerOptions{
		Level:     parseLevel(cfg.Level),
		AddSource: cfg.AddSource,
	}

	var h slog.Handler
	if strings.EqualFold(strings.TrimSpace(cfg.Format), "json") {
		h = slog.NewJSONHandler(out, opts)
	} else {
		h = slog.NewTextHandler(out, opts)
	}

	setDefault(slog.New(h), c)
	return nil
}

func resolveWriter(cfg Config) (io.Writer, io.Closer, error) {
	filename := strings.TrimSpace(cfg.Filename)
	if filename == "" {
		return os.Stdout, nil, nil
	}

	dir := filepath.Dir(filename)
	if dir != "" && dir != "." {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Fprintf(os.Stderr, "logger: create log dir %q: %v; using stdout only\n", dir, err)
			return os.Stdout, nil, nil
		}
	}

	f, err := os.OpenFile(filename, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger: open log file %q: %v; using stdout only\n", filename, err)
		return os.Stdout, nil, nil
	}
	return io.MultiWriter(os.Stdout, f), f, nil
}

// Close 关闭 Init 打开的日志文件（若有）。
func Close() error {
	mu.Lock()
	defer mu.Unlock()
	if closer == nil {
		return nil
	}
	err := closer.Close()
	closer = nil
	return err
}

func setDefault(l *slog.Logger, c io.Closer) {
	if l == nil {
		return
	}
	mu.Lock()
	if closer != nil {
		_ = closer.Close()
	}
	defaultLogger = l
	closer = c
	mu.Unlock()
	slog.SetDefault(l)
}

// Default 返回当前包内默认 logger。
func Default() *slog.Logger {
	mu.RLock()
	defer mu.RUnlock()
	return defaultLogger
}

func Debug(msg string, args ...any) { Default().Debug(msg, args...) }
func Info(msg string, args ...any)  { Default().Info(msg, args...) }
func Warn(msg string, args ...any)  { Default().Warn(msg, args...) }
func Error(msg string, args ...any) { Default().Error(msg, args...) }

func DebugContext(ctx context.Context, msg string, args ...any) {
	Default().DebugContext(ctx, msg, args...)
}
func InfoContext(ctx context.Context, msg string, args ...any) {
	Default().InfoContext(ctx, msg, args...)
}
func WarnContext(ctx context.Context, msg string, args ...any) {
	Default().WarnContext(ctx, msg, args...)
}
func ErrorContext(ctx context.Context, msg string, args ...any) {
	Default().ErrorContext(ctx, msg, args...)
}

func parseLevel(level string) slog.Level {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "debug":
		return slog.LevelDebug
	case "warn", "warning":
		return slog.LevelWarn
	case "error":
		return slog.LevelError
	default:
		return slog.LevelInfo
	}
}
