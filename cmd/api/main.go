package main

import (
	"log"
	"os"

	"github.com/tmhashimoto/sbx-sample/internal/application"
	"github.com/tmhashimoto/sbx-sample/internal/infrastructure/memory"
	httpapi "github.com/tmhashimoto/sbx-sample/internal/interfaces/http"
)

func main() {
	addr := ":8080"
	if v := os.Getenv("ADDR"); v != "" {
		addr = v
	}

	repo := memory.NewTaskRepository()
	svc := application.NewTaskService(repo)
	router := httpapi.NewRouter(svc)

	log.Printf("listening on %s (OpenAPI docs at /docs)", addr)
	if err := router.Run(addr); err != nil {
		log.Fatal(err)
	}
}
