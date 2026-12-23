// Package dto defines the JSON contract independently of Gin and GORM.
package dto

import "time"

// CreateUserRequest represents the create user request
type CreateUserRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email,max=100"`
}

// UserIDRequest 是只携带用户 ID 的请求
type UserIDRequest struct {
	ID uint `json:"id" binding:"required"`
}

// UpdateUserRequest 是更新用户的请求，ID 指向要更新的用户
type UpdateUserRequest struct {
	ID       uint   `json:"id" binding:"required"`
	Username string `json:"username" binding:"omitempty,min=3,max=50"`
	Email    string `json:"email" binding:"omitempty,email,max=100"`
	Status   *int   `json:"status" binding:"omitempty,oneof=0 1"`
}

// ListUsersRequest 是分页查询用户的请求
type ListUsersRequest struct {
	Page     int `json:"page" binding:"omitempty,min=1,max=1000000"`
	PageSize int `json:"page_size" binding:"omitempty,min=1,max=100"`
}

type UserResponse struct {
	ID        uint      `json:"id"`
	Username  string    `json:"username"`
	Email     string    `json:"email"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
type ListUsersResponse struct {
	List     []UserResponse `json:"list"`
	Total    int64          `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"page_size"`
}
