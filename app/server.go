package app

import (
	"context"
	"log"
	"net"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go-starter-kit-w-grpc/app/auth"
	"go-starter-kit-w-grpc/app/user"
	authRepo "go-starter-kit-w-grpc/app/auth/repository"
	userRepo "go-starter-kit-w-grpc/app/user/repository"
	"go-starter-kit-w-grpc/config"
	"go-starter-kit-w-grpc/gen/authpb"
	"go-starter-kit-w-grpc/gen/userpb"
)

// Server wraps gRPC server and configuration
type Server struct {
	grpcServer *grpc.Server
	cfg        *config.Config
	authRepo   authRepo.AuthRepository
	userRepo   userRepo.UserRepository
}

// NewServer creates a new gRPC server instance
func NewServer(
	cfg *config.Config,
	authRepo authRepo.AuthRepository,
	userRepo userRepo.UserRepository,
) *Server {
	return &Server{
		cfg:      cfg,
		authRepo: authRepo,
		userRepo: userRepo,
	}
}

// Start starts the gRPC server
func (s *Server) Start() error {
	// Create listener
	listener, err := net.Listen("tcp", s.cfg.App.GrpcPort)
	if err != nil {
		return err
	}

	// Create gRPC server with interceptors
	s.grpcServer = grpc.NewServer(
		grpc.ChainUnaryInterceptor(
			s.loggingUnaryInterceptor(),
			s.recoveryUnaryInterceptor(),
		),
	)

	// Register services
	authHandler := auth.NewHandler(s.authRepo, s.cfg.App)
	userHandler := user.NewHandler(s.userRepo)

	authpb.RegisterAuthServiceServer(s.grpcServer, authHandler)
	userpb.RegisterUserServiceServer(s.grpcServer, userHandler)

	log.Printf("🚀 gRPC server listening on %s", s.cfg.App.GrpcPort)

	// Start server (blocking)
	return s.grpcServer.Serve(listener)
}

// Stop stops the gRPC server gracefully
func (s *Server) Stop() {
	if s.grpcServer != nil {
		s.grpcServer.GracefulStop()
		log.Println("✅ gRPC server stopped gracefully")
	}
}

// ====== Interceptors ======

// loggingUnaryInterceptor logs all unary RPC calls
func (s *Server) loggingUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (interface{}, error) {
		log.Printf("📞 RPC Call: %s", info.FullMethod)
		
		// Call the actual handler
		resp, err := handler(ctx, req)
		
		// Log result
		if err != nil {
			log.Printf("❌ RPC Error in %s: %v", info.FullMethod, err)
		} else {
			log.Printf("✅ RPC Success: %s", info.FullMethod)
		}
		
		return resp, err
	}
}

// recoveryUnaryInterceptor recovers from panics in RPC handlers
func (s *Server) recoveryUnaryInterceptor() grpc.UnaryServerInterceptor {
	return func(
		ctx context.Context,
		req interface{},
		info *grpc.UnaryServerInfo,
		handler grpc.UnaryHandler,
	) (resp interface{}, err error) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("🔥 Panic in %s: %v", info.FullMethod, r)
				err = status.Error(codes.Internal, "internal server error")
			}
		}()
		
		return handler(ctx, req)
	}
}
