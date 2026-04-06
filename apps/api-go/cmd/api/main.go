package main

import (
	"log"
	"net/http"

	"github.com/gothinkster/realworld/apps/api-go/internal/app"
	"github.com/gothinkster/realworld/apps/api-go/internal/config"
)

func main() {
	cfg := config.Load()
	handler, err := app.New(cfg)
	if err != nil {
		log.Fatal(err)
	}

	log.Printf("api-go listening on :%s", cfg.Port)
	log.Fatal(http.ListenAndServe(":"+cfg.Port, handler))
}
