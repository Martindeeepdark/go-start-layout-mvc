package service

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"go-start-layout-mvc/internal/dto"
	"go-start-layout-mvc/internal/model"
	"go-start-layout-mvc/internal/repository"
)

var (
	ErrUserNotFound = errors.New("用户不存在")
	ErrUserExists   = errors.New("用户已存在")
)

type UserService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{repo: repo}
}

func userResponse(u *model.User) *dto.UserResponse {
	return &dto.UserResponse{ID: u.ID, Username: u.Username, Email: u.Email, Status: u.Status, CreatedAt: u.CreatedAt, UpdatedAt: u.UpdatedAt}
}

func (s *UserService) Create(ctx context.Context, req *dto.CreateUserRequest) (*dto.UserResponse, error) {
	u := &model.User{Username: req.Username, Email: req.Email, Status: model.UserActive}
	if err := s.repo.Create(ctx, u); err != nil {
		return nil, userError(err)
	}
	return userResponse(u), nil
}

func (s *UserService) Get(ctx context.Context, req *dto.UserIDRequest) (*dto.UserResponse, error) {
	u, err := s.repo.FindByID(ctx, req.ID)
	if err != nil {
		return nil, userError(err)
	}
	return userResponse(u), nil
}

func (s *UserService) Update(ctx context.Context, req *dto.UpdateUserRequest) (*dto.UserResponse, error) {
	u, err := s.repo.Patch(ctx, req.ID, repository.UserPatch{Username: req.Username, Email: req.Email, Status: req.Status})
	if err != nil {
		return nil, userError(err)
	}
	return userResponse(u), nil
}

func (s *UserService) Delete(ctx context.Context, id uint) error {
	return userError(s.repo.Delete(ctx, id))
}

func (s *UserService) List(ctx context.Context, req *dto.ListUsersRequest) (*dto.ListUsersResponse, error) {
	page, size := req.Page, req.PageSize
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 20
	}
	users, total, err := s.repo.List(ctx, page, size)
	if err != nil {
		return nil, err
	}
	result := &dto.ListUsersResponse{List: make([]dto.UserResponse, 0, len(users)), Total: total, Page: page, PageSize: size}
	for _, u := range users {
		result.List = append(result.List, *userResponse(u))
	}
	return result, nil
}

func userError(err error) error {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return ErrUserExists
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrUserNotFound
	}
	return err
}
