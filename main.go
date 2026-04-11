package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/sandoxlabs99/api/internal/app"
)

var Version string = "dev"

func main() {
	application := app.New(Version)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := application.Start(ctx); err != nil {
		srvErrMsg := fmt.Sprintf("Server encountered an error: %v", err)
		application.Deps.Logger.Fatal(srvErrMsg)
	}
}
