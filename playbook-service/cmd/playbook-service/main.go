package main

import (
	// "log"
	// "net/http"
	"time"
	"fmt"
	"os"
	"github.com/gin-gonic/gin"

//	"github.com/OrazKhairulla/playbook-crud/internal/adapters/http"
	inmem "github.com/OrazKhairulla/playbook-crud/internal/adapters/repo/inmemory"
	"github.com/OrazKhairulla/playbook-crud/internal/usecase"
	"github.com/OrazKhairulla/playbook-crud/playbook-service/config"
	"github.com/OrazKhairulla/playbook-crud/playbook-service/internal/app"
	"context"
)

func main() {
	ctx := context.Background()

	cfg, err := config.New()
	if err != nil {
		fmt.Println("Config Error:", err)
		os.Exit(1)
	}

	app, err := app.New(ctx, cfg)
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}

	err = app.Run()
	if err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
