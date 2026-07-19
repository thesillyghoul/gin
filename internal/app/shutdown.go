package app

import (
	"context"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func (a *App) AwaitShutdown() error {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := a.Server.Shutdown(ctx); err != nil {
		return err
	}
	if err := a.Database.Conn.Close(); err != nil {
		return err
	}
	return nil
}
