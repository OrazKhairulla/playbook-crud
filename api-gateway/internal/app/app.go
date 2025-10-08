package app

import (
	"github.com/OrazKhairulla/playbook-crud/api-gateway/config"
	"go.uber.org/zap"
)

type App struct {
	cfg *config.Config
	log *zap.Logger
}

func NewApp(cfg *config.Config, log *zap.Logger) *App {
	log, err := NewLogger(cfg)
	if err == nil {
		return nil
	}
	log.Debug("Zap logger is initialized", zap.String("mode", cfg.ZapLogger.Mode), zap.String("directory", cfg.ZapLogger.Directory))

	return &App{
		cfg: cfg,
		log: log,
	}
}
