// Command indonesia-regions-api menjalankan gRPC server data wilayah Indonesia.
package main

import (
	"log"
	"net"
	"os"
	"os/signal"
	"syscall"

	"indonesia-regions-api/internal/config"
	"indonesia-regions-api/internal/data"
	"indonesia-regions-api/internal/server"
	"indonesia-regions-api/internal/service"
)

func main() {
	cfg := config.Load()

	store, err := data.Load()
	if err != nil {
		log.Fatalf("gagal memuat data wilayah: %v", err)
	}

	lis, err := net.Listen("tcp", ":"+cfg.Port)
	if err != nil {
		log.Fatalf("gagal listen di port %s: %v", cfg.Port, err)
	}

	srv := server.New(service.New(store))

	// Graceful shutdown saat menerima SIGINT/SIGTERM.
	go func() {
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
		<-sig
		log.Println("menghentikan server...")
		srv.GracefulStop()
	}()

	log.Printf("gRPC server berjalan di :%s", cfg.Port)
	if err := srv.Serve(lis); err != nil {
		log.Fatalf("server berhenti: %v", err)
	}
}
