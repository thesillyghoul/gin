package main

import (
	"log"
	"net/http"

	"github.com/thesillyghoul/template/internal/app"
)

func main() {
	a, err := app.New()
	if err != nil {
		log.Fatalf("Error: Init failure: %v", err)
	}
	a.RegisterRoutes()

	go func() {
		log.Printf("Server: Listening on %s", a.Config.Port)
		if err := a.Server.ListenAndServe(); err != http.ErrServerClosed {
			log.Fatalf("Error: Listen failure: %v", err)
		}
	}()

	if err := a.AwaitShutdown(); err != nil {
		log.Fatalf("Error: Shutdown failure: %v", err)
	}
}
