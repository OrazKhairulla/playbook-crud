package main

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/OrazKhairulla/playbook-crud/internal/adapters/http"
	inmem "github.com/OrazKhairulla/playbook-crud/internal/adapters/repo/inmemory"
	"github.com/OrazKhairulla/playbook-crud/internal/usecase"
)

func main() {
	r := gin.Default()

	// init in-memory repo (replace with Mongo/Postgres implementation later)
	repo := inmem.NewInMemoryPlaybookRepo()
	uc := usecase.NewPlaybookUsecase(repo)

	h := http.NewPlaybookHandler(uc)

	api := r.Group("/api")
	{
		pb := api.Group("/playbook")
		{
			pb.POST("", h.Create)
			pb.GET("", h.GetAll)
			pb.GET(":id", h.GetByID)
			pb.PUT(":id", h.Update)
			pb.DELETE(":id", h.Delete)
		}
	}

	srv := &http.Server{
		Addr:    ":8080",
		Handler: r,
		// Good practice: set timeouts
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	log.Println("starting server on :8080")
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server failed: %v", err)
	}
}
