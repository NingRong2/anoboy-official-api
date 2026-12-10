package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/NingRong2/anoboy-official-api/internal/config"
	"github.com/NingRong2/anoboy-official-api/internal/server"
)

func main() {
	cfg := config.Load()
	spec, err := os.ReadFile("openapi.yaml")
	if err != nil {
		spec = []byte("openapi: 3.1.0\ninfo:\n  title: anoBoy Official Public API\n  version: 1.0.0\n")
	}
	srv := server.New(cfg, spec)
	defer srv.Close()

	httpSrv := &http.Server{
		Addr: ":" + cfg.Port, Handler: srv.Handler(),
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 15 * time.Second,
		WriteTimeout: 20 * time.Second, IdleTimeout: 60 * time.Second,
	}
	go func() {
		log.Printf("anoBoy Official Public API listening on :%s", cfg.Port)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(ctx)
}