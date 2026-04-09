package main

import (
	"fmt"

	"github.com/sandoxlabs99/api/internal/app"
)

func main() {
	application := app.New()

	if err := application.Start(); err != nil {
		srvErrMsg := fmt.Sprintf("Server failed to start: %v", err)
		application.Logger.Fatal(srvErrMsg)
	}
}
