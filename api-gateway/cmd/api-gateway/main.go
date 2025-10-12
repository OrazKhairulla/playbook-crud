package main

import (
	"fmt"
	"os"

	"github.com/OrazKhairulla/playbook-crud/api-gateway/config"
	"github.com/OrazKhairulla/playbook-crud/api-gateway/internal/app"
)

func main() {
	cfg, err := config.New()
	if err != nil {
		fmt.Println("Config Error:", err)
		os.Exit(1)
	}

	app, err := app.NewApp(cfg)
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
