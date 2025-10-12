package app

import (
	"github.com/OrazKhairulla/playbook-crud/api-gateway/config"
	"github.com/OrazKhairulla/playbook-crud/api-gateway/internal/adapter/http/server/handler"
	"go.uber.org/zap"
)

const serviceName = "api-gateway"

type App struct {
	cfg *config.Config
	log *zap.Logger

	httpServer *handler.API
}

func NewApp(cfg *config.Config) (*App, error) {
	log, err := NewLogger(cfg)
	if err != nil {
		return nil, err
	}
	log.Debug("Zap logger is initialized", zap.String("mode", cfg.ZapLogger.Mode), zap.String("directory", cfg.ZapLogger.Directory))

	httpServer := handler.New(cfg.HTTPServer, log)

	return &App{
		cfg: cfg,
		log: log,

		httpServer: httpServer,
	}, nil
}

func (a *App) Run() error {
	return a.httpServer.Run()
}

func (a *App) Stop() error {
	return nil
}
