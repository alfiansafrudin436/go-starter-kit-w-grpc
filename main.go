package main

import (
	"log"
	"os"
	"os/signal"
	"syscall"

	"go-starter-kit-w-grpc/app"
	authRepo "go-starter-kit-w-grpc/app/auth/repository"
	userRepo "go-starter-kit-w-grpc/app/user/repository"
	"go-starter-kit-w-grpc/config"
)

func main() {
	// Load configuration
	cfg, err := config.InitConfig()
	if err != nil {
		log.Fatalf("❌ Failed to load configuration: %v", err)
	}

	log.Printf("📋 Config loaded: %+v", cfg.App)

	// Initialize database repositories
	authRepository, err := authRepo.New(cfg.DB.Master)
	if err != nil {
		log.Fatalf("❌ Failed to initialize auth repository: %v", err)
	}
	defer authRepository.Close()

	userRepository, err := userRepo.New(cfg.DB.Master)
	if err != nil {
		log.Fatalf("❌ Failed to initialize user repository: %v", err)
	}
	defer userRepository.Close()

	// Create gRPC server
	grpcServer := app.NewServer(cfg, authRepository, userRepository)

	// Start server in a goroutine
	go func() {
		if err := grpcServer.Start(); err != nil {
			log.Fatalf("❌ Failed to start gRPC server: %v", err)
		}
	}()

	// Handle graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	<-sigChan
	log.Println("📛 Shutdown signal received, stopping server...")
	grpcServer.Stop()
}
