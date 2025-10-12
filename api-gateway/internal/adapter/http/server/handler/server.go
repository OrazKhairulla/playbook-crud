package handler

import (
	"fmt"
	"net/http"

	"github.com/OrazKhairulla/playbook-crud/api-gateway/config"
	"github.com/OrazKhairulla/playbook-crud/api-gateway/internal/adapter/http/server/middleware"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

const serverIPAddress = "0.0.0.0:%d"

type API struct {
	server *gin.Engine
	cfg    config.HTTPServer
	addr   string
	log    *zap.Logger

	PlaybookHandler *PlaybookHandler
}

func New(cfg config.HTTPServer, logger *zap.Logger) *API {
	gin.SetMode(cfg.Mode)
	server := gin.New()

	corsConfig := middleware.CorsConfig{
		AllowedOrigins: []string{"http://localhost:5173"},
		AllowedMethods: []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders: []string{"Content-Type", "Authorization"},
	}

	middleware.SetCorsConfig(&corsConfig)
	server.Use(middleware.CorsMiddleware())

	playbookHandler := NewPlaybook()

	api := &API{
		server:          server,
		cfg:             cfg,
		addr:            fmt.Sprintf(serverIPAddress, cfg.Port),
		log:             logger,
		PlaybookHandler: playbookHandler,
	}

	api.setupRoutes()

	return api
}

func (a *API) setupRoutes() {
	a.server.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": "OK"})
	})

	v1 := a.server.Group("/api/v1")
	{
		v1.POST("/playbooks", a.PlaybookHandler.Create)
		v1.GET("/playbooks", a.PlaybookHandler.GetAll)
	}
}

func (a *API) Run() error {
	return a.server.Run(a.addr)
}
