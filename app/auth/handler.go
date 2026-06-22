package auth

import (
	"context"
	"errors"
	"strings"

	"go-starter-kit-w-grpc/app/auth/repository"
	"go-starter-kit-w-grpc/config"
	"go-starter-kit-w-grpc/gen/authpb"
	"go-starter-kit-w-grpc/utils"
)

// AuthHandler implements the gRPC AuthServiceServer
type AuthHandler struct {
	authpb.UnimplementedAuthServiceServer
	repo   repository.AuthRepository
	appCfg *config.App
}

// NewHandler creates a new AuthHandler instance
func NewHandler(repo repository.AuthRepository, appCfg *config.App) *AuthHandler {
	return &AuthHandler{
		repo:   repo,
		appCfg: appCfg,
	}
}

// Login handles user login
func (h *AuthHandler) Login(ctx context.Context, req *authpb.LoginRequest) (*authpb.LoginResponse, error) {
	// Validate input
	if err := h.validateLoginRequest(req); err != nil {
		return nil, err
	}

	// Get user by email
	user, err := h.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		return nil, utils.ErrUnauthenticated("invalid email or password")
	}

	// Verify password
	if !utils.VerifyPassword(user.PasswordHash, req.Password) {
		return nil, utils.ErrUnauthenticated("invalid email or password")
	}

	// Generate tokens
	accessToken, err := utils.GenerateToken(user.ID, user.Email, h.appCfg.JWT.AccessTokenDuration)
	if err != nil {
		return nil, utils.ErrInternal("failed to generate access token")
	}

	refreshToken, err := utils.GenerateToken(user.ID, user.Email, h.appCfg.JWT.RefreshTokenDuration)
	if err != nil {
		return nil, utils.ErrInternal("failed to generate refresh token")
	}

	return &authpb.LoginResponse{
		UserId:       user.ID,
		Email:        user.Email,
		FullName:     user.FullName,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
		ExpiresIn:    int32(h.appCfg.JWT.AccessTokenDuration.Seconds()),
	}, nil
}

// Register handles user registration
func (h *AuthHandler) Register(ctx context.Context, req *authpb.RegisterRequest) (*authpb.RegisterResponse, error) {
	// Validate input
	if err := h.validateRegisterRequest(req); err != nil {
		return nil, err
	}

	// Check if email already exists
	existingUser, err := h.repo.GetByEmail(ctx, req.Email)
	if err == nil && existingUser.ID != 0 {
		return nil, utils.ErrAlreadyExists("email already registered")
	}

	// Hash password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.ErrInternal("failed to process password")
	}

	// Create user
	newUser, err := h.repo.Create(ctx, repository.CreateUserParams{
		Email:        req.Email,
		PasswordHash: hashedPassword,
		FullName:     req.FullName,
	})
	if err != nil {
		return nil, utils.ErrInternal("failed to create user")
	}

	return &authpb.RegisterResponse{
		UserId:   newUser.ID,
		Email:    newUser.Email,
		FullName: newUser.FullName,
		Message:  "user registered successfully",
	}, nil
}

// ValidateToken handles token validation
func (h *AuthHandler) ValidateToken(ctx context.Context, req *authpb.ValidateTokenRequest) (*authpb.ValidateTokenResponse, error) {
	if req.Token == "" {
		return nil, utils.ErrInvalidArgument("token is required")
	}

	// Parse and validate token
	claims, err := utils.ValidateToken(req.Token, h.appCfg.JWT.Secret)
	if err != nil {
		return nil, utils.ErrUnauthenticated("invalid or expired token")
	}

	// Get user to retrieve full details
	user, err := h.repo.GetByID(ctx, claims.UserID)
	if err != nil {
		return nil, utils.ErrNotFound("user not found")
	}

	return &authpb.ValidateTokenResponse{
		UserId:   user.ID,
		Email:    user.Email,
		FullName: user.FullName,
		IsValid:  true,
	}, nil
}

// RefreshToken handles token refresh
func (h *AuthHandler) RefreshToken(ctx context.Context, req *authpb.RefreshTokenRequest) (*authpb.RefreshTokenResponse, error) {
	if req.RefreshToken == "" {
		return nil, utils.ErrInvalidArgument("refresh_token is required")
	}

	// Validate refresh token
	claims, err := utils.ValidateToken(req.RefreshToken, h.appCfg.JWT.Secret)
	if err != nil {
		return nil, utils.ErrUnauthenticated("invalid or expired refresh token")
	}

	// Generate new access token
	accessToken, err := utils.GenerateToken(claims.UserID, claims.Email, h.appCfg.JWT.AccessTokenDuration)
	if err != nil {
		return nil, utils.ErrInternal("failed to generate access token")
	}

	// Generate new refresh token
	newRefreshToken, err := utils.GenerateToken(claims.UserID, claims.Email, h.appCfg.JWT.RefreshTokenDuration)
	if err != nil {
		return nil, utils.ErrInternal("failed to generate refresh token")
	}

	return &authpb.RefreshTokenResponse{
		AccessToken:  accessToken,
		RefreshToken: newRefreshToken,
		ExpiresIn:    int32(h.appCfg.JWT.AccessTokenDuration.Seconds()),
	}, nil
}

// ForgotPassword handles forgot password request
func (h *AuthHandler) ForgotPassword(ctx context.Context, req *authpb.ForgotPasswordRequest) (*authpb.ForgotPasswordResponse, error) {
	if req.Email == "" {
		return nil, utils.ErrInvalidArgument("email is required")
	}

	// Check if user exists
	_, err := h.repo.GetByEmail(ctx, req.Email)
	if err != nil {
		// Don't reveal if email exists or not for security
		return &authpb.ForgotPasswordResponse{
			Message: "if email exists, password reset link has been sent",
		}, nil
	}

	// TODO: Send password reset email
	// For now, just return success message

	return &authpb.ForgotPasswordResponse{
		Message: "if email exists, password reset link has been sent",
	}, nil
}

// ResetPassword handles password reset
func (h *AuthHandler) ResetPassword(ctx context.Context, req *authpb.ResetPasswordRequest) (*authpb.ResetPasswordResponse, error) {
	if err := h.validateResetPasswordRequest(req); err != nil {
		return nil, err
	}

	// Validate reset token
	claims, err := utils.ValidateToken(req.Token, h.appCfg.JWT.Secret)
	if err != nil {
		return nil, utils.ErrUnauthenticated("invalid or expired reset token")
	}

	// Hash new password
	hashedPassword, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, utils.ErrInternal("failed to process password")
	}

	// Update user password
	_, err = h.repo.UpdatePassword(ctx, repository.UpdatePasswordParams{
		ID:           claims.UserID,
		PasswordHash: hashedPassword,
	})
	if err != nil {
		return nil, utils.ErrInternal("failed to update password")
	}

	return &authpb.ResetPasswordResponse{
		Message: "password reset successfully",
	}, nil
}

// ====== Validation Helpers ======

func (h *AuthHandler) validateLoginRequest(req *authpb.LoginRequest) error {
	if req.Email == "" {
		return utils.ErrInvalidArgument("email is required")
	}
	if req.Password == "" {
		return utils.ErrInvalidArgument("password is required")
	}
	if !utils.IsValidEmail(req.Email) {
		return utils.ErrInvalidArgument("invalid email format")
	}
	return nil
}

func (h *AuthHandler) validateRegisterRequest(req *authpb.RegisterRequest) error {
	if req.Email == "" {
		return utils.ErrInvalidArgument("email is required")
	}
	if req.Password == "" {
		return utils.ErrInvalidArgument("password is required")
	}
	if req.ConfirmPassword == "" {
		return utils.ErrInvalidArgument("confirm_password is required")
	}
	if req.FullName == "" {
		return utils.ErrInvalidArgument("full_name is required")
	}
	if !utils.IsValidEmail(req.Email) {
		return utils.ErrInvalidArgument("invalid email format")
	}
	if req.Password != req.ConfirmPassword {
		return utils.ErrInvalidArgument("passwords do not match")
	}
	if len(req.Password) < 8 {
		return utils.ErrInvalidArgument("password must be at least 8 characters")
	}
	return nil
}

func (h *AuthHandler) validateResetPasswordRequest(req *authpb.ResetPasswordRequest) error {
	if req.Token == "" {
		return utils.ErrInvalidArgument("token is required")
	}
	if req.Password == "" {
		return utils.ErrInvalidArgument("password is required")
	}
	if req.ConfirmPassword == "" {
		return utils.ErrInvalidArgument("confirm_password is required")
	}
	if req.Password != req.ConfirmPassword {
		return utils.ErrInvalidArgument("passwords do not match")
	}
	if len(req.Password) < 8 {
		return utils.ErrInvalidArgument("password must be at least 8 characters")
	}
	return nil
}
