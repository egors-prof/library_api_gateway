package main

import (
	"log"
	"net/http"

	"github.com/egors-prof/library_api_gateway/internal/router"
	"github.com/egors-prof/library_api_gateway/internal/config"


)

func main() {
	cfg := config.Load()

	r := router.Setup(cfg)
	log.Printf("API Gateway listening on %s", cfg.Port)
	err := http.ListenAndServe(cfg.Port, r)
	if err != nil {
		log.Fatal(err)
		return
	}
}
