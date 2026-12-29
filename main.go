// Command indonesia-regions-api menjalankan REST API data wilayah Indonesia.
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"indonesia-regions-api/internal/config"
	"indonesia-regions-api/internal/data"
	"indonesia-regions-api/internal/httpapi"
	"indonesia-regions-api/internal/service"
)

func main() {
	cfg := config.Load()

	store, err := data.Load()
	if err != nil {
		log.Fatalf("gagal memuat data wilayah: %v", err)
	}

	srv := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           httpapi.New(service.New(store)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// Graceful shutdown saat menerima SIGINT/SIGTERM.
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		log.Println("menghentikan server...")
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	log.Printf("REST API berjalan di :%s (dokumentasi: /docs)", cfg.Port)
	if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatalf("server berhenti: %v", err)
	}
}
