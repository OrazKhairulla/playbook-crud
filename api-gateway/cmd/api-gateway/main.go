package main

import (
	"fmt"
	"os"

	"github.com/OrazKhairulla/playbook-crud/api-gateway/config"
)

func main() {
	_, err := config.New()
	if err != nil {
		fmt.Println("Config Error:", err)
		os.Exit(1)
	}
}
