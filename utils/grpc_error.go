package utils

import (
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ErrInvalidArgument returns a gRPC error with InvalidArgument status code
func ErrInvalidArgument(msg string) error {
	return status.Error(codes.InvalidArgument, msg)
}

// ErrUnauthenticated returns a gRPC error with Unauthenticated status code
func ErrUnauthenticated(msg string) error {
	return status.Error(codes.Unauthenticated, msg)
}

// ErrPermissionDenied returns a gRPC error with PermissionDenied status code
func ErrPermissionDenied(msg string) error {
	return status.Error(codes.PermissionDenied, msg)
}

// ErrNotFound returns a gRPC error with NotFound status code
func ErrNotFound(msg string) error {
	return status.Error(codes.NotFound, msg)
}

// ErrAlreadyExists returns a gRPC error with AlreadyExists status code
func ErrAlreadyExists(msg string) error {
	return status.Error(codes.AlreadyExists, msg)
}

// ErrInternal returns a gRPC error with Internal status code
func ErrInternal(msg string) error {
	return status.Error(codes.Internal, msg)
}

// ErrUnavailable returns a gRPC error with Unavailable status code
func ErrUnavailable(msg string) error {
	return status.Error(codes.Unavailable, msg)
}

// ErrDeadlineExceeded returns a gRPC error with DeadlineExceeded status code
func ErrDeadlineExceeded(msg string) error {
	return status.Error(codes.DeadlineExceeded, msg)
}
