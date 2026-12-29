// Package config membaca konfigurasi aplikasi dari environment variable.
package config

import "os"

type Config struct {
	// Port tempat gRPC server mendengarkan, contoh: "50051".
	Port string
}

// Load membaca konfigurasi; nilai default dipakai jika env tidak diset.
func Load() Config {
	return Config{
		Port: getEnv("PORT", "50051"),
	}
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
