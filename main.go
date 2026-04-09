package main

import (
	"log"

	"github.com/sandoxlabs99/api/internal/app"
)

func main() {
	application := app.New()

	if err := application.Start(); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
