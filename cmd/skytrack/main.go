package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"

	"github.com/wyw14/cry-123/internal/api"
)

func main() {
	settings, err := loadConfig()
	if err != nil {
		log.Fatal(err)
	}
	system, err := api.NewSystem(settings.DataDir)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: settings.Address, Handler: system.Handler()}
	stopContext, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	serveErrors := make(chan error, 1)
	go func() {
		serveErrors <- server.ListenAndServe()
	}()
	select {
	case err := <-serveErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-stopContext.Done():
		shutdownContext, cancel := context.WithTimeout(context.Background(), settings.ShutdownTimeout)
		defer cancel()
		if err := server.Shutdown(shutdownContext); err != nil {
			log.Printf("http shutdown: %v", err)
		}
		if err := system.Shutdown(shutdownContext); err != nil {
			log.Printf("state snapshot: %v", err)
		}
	}
}
