// Package server merakit gRPC server: mendaftarkan service dan reflection.
package server

import (
	"google.golang.org/grpc"
	"google.golang.org/grpc/reflection"

	regionv1 "indonesia-regions-api/internal/pb/region/v1"
	"indonesia-regions-api/internal/service"
)

// New membuat *grpc.Server dengan RegionService terdaftar.
// Reflection diaktifkan agar tool seperti grpcurl/Postman bisa membaca kontrak.
func New(region *service.RegionService) *grpc.Server {
	srv := grpc.NewServer()
	regionv1.RegisterRegionServiceServer(srv, region)
	reflection.Register(srv)
	return srv
}
