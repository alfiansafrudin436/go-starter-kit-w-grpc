package user

import (
	"context"

	"go-starter-kit-w-grpc/app/user/repository"
	"go-starter-kit-w-grpc/gen/userpb"
	"go-starter-kit-w-grpc/utils"
)

// UserHandler implements the gRPC UserServiceServer
type UserHandler struct {
	userpb.UnimplementedUserServiceServer
	repo repository.UserRepository
}

// NewHandler creates a new UserHandler instance
func NewHandler(repo repository.UserRepository) *UserHandler {
	return &UserHandler{
		repo: repo,
	}
}

// GetAll returns all users with pagination
func (h *UserHandler) GetAll(ctx context.Context, req *userpb.GetAllRequest) (*userpb.GetAllResponse, error) {
	// Validate input
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 10
	}

	// Calculate offset
	offset := (req.Page - 1) * req.Limit

	// Get users
	users, err := h.repo.GetAll(ctx, repository.GetAllParams{
		Limit:  req.Limit,
		Offset: offset,
	})
	if err != nil {
		return nil, utils.ErrInternal("failed to fetch users")
	}

	// Get total count
	total, err := h.repo.GetTotal(ctx)
	if err != nil {
		return nil, utils.ErrInternal("failed to fetch user count")
	}

	// Convert to proto messages
	protoUsers := make([]*userpb.User, len(users))
	for i, u := range users {
		protoUsers[i] = &userpb.User{
			Id:        u.ID,
			Email:     u.Email,
			FullName:  u.FullName,
			CreatedAt: u.CreatedAt.Unix(),
			UpdatedAt: u.UpdatedAt.Unix(),
		}
	}

	return &userpb.GetAllResponse{
		Users: protoUsers,
		Total: total,
		Page:  req.Page,
		Limit: req.Limit,
	}, nil
}

// GetByID returns a user by ID
func (h *UserHandler) GetByID(ctx context.Context, req *userpb.GetByIDRequest) (*userpb.GetByIDResponse, error) {
	// Validate input
	if req.Id < 1 {
		return nil, utils.ErrInvalidArgument("invalid user id")
	}

	// Get user
	u, err := h.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, utils.ErrNotFound("user not found")
	}

	return &userpb.GetByIDResponse{
		User: &userpb.User{
			Id:        u.ID,
			Email:     u.Email,
			FullName:  u.FullName,
			CreatedAt: u.CreatedAt.Unix(),
			UpdatedAt: u.UpdatedAt.Unix(),
		},
	}, nil
}

// Update updates user information
func (h *UserHandler) Update(ctx context.Context, req *userpb.UpdateRequest) (*userpb.UpdateResponse, error) {
	// Validate input
	if req.Id < 1 {
		return nil, utils.ErrInvalidArgument("invalid user id")
	}
	if req.Email == "" {
		return nil, utils.ErrInvalidArgument("email is required")
	}
	if req.FullName == "" {
		return nil, utils.ErrInvalidArgument("full_name is required")
	}
	if !utils.IsValidEmail(req.Email) {
		return nil, utils.ErrInvalidArgument("invalid email format")
	}

	// Check if user exists
	_, err := h.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, utils.ErrNotFound("user not found")
	}

	// Update user
	u, err := h.repo.Update(ctx, repository.UpdateUserParams{
		ID:       req.Id,
		Email:    req.Email,
		FullName: req.FullName,
	})
	if err != nil {
		return nil, utils.ErrInternal("failed to update user")
	}

	return &userpb.UpdateResponse{
		User: &userpb.User{
			Id:        u.ID,
			Email:     u.Email,
			FullName:  u.FullName,
			CreatedAt: u.CreatedAt.Unix(),
			UpdatedAt: u.UpdatedAt.Unix(),
		},
		Message: "user updated successfully",
	}, nil
}

// Delete deletes a user
func (h *UserHandler) Delete(ctx context.Context, req *userpb.DeleteRequest) (*userpb.DeleteResponse, error) {
	// Validate input
	if req.Id < 1 {
		return nil, utils.ErrInvalidArgument("invalid user id")
	}

	// Check if user exists
	_, err := h.repo.GetByID(ctx, req.Id)
	if err != nil {
		return nil, utils.ErrNotFound("user not found")
	}

	// Delete user
	err = h.repo.Delete(ctx, req.Id)
	if err != nil {
		return nil, utils.ErrInternal("failed to delete user")
	}

	return &userpb.DeleteResponse{
		Message: "user deleted successfully",
	}, nil
}
