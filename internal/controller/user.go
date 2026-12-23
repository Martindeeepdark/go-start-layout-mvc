package controller

import (
	"errors"

	"github.com/gin-gonic/gin"
	"go-start-layout-mvc/internal/model"
	"go-start-layout-mvc/internal/service"
	"go-start-layout-mvc/pkg/httpx/response"
)

// UserController represents the user controller
type UserController struct {
	service *service.Service
}

// NewUserController creates a new user controller instance
func NewUserController(service *service.Service) *UserController {
	return &UserController{service: service}
}

// CreateRequest represents the create user request
type CreateRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email,max=100"`
}

// IDRequest 是只携带用户 ID 的请求
type IDRequest struct {
	ID uint `json:"id" binding:"required"`
}

// UpdateRequest 是更新用户的请求，ID 指向要更新的用户
type UpdateRequest struct {
	ID       uint   `json:"id" binding:"required"`
	Username string `json:"username" binding:"omitempty,min=3,max=50"`
	Email    string `json:"email" binding:"omitempty,email,max=100"`
	Status   *int   `json:"status" binding:"omitempty,oneof=0 1"`
}

// ListRequest 是分页查询用户的请求
type ListRequest struct {
	Page     int `json:"page" binding:"omitempty,min=1,max=1000000"`
	PageSize int `json:"page_size" binding:"omitempty,min=1,max=100"`
}

// Create creates a new user
func (ctrl *UserController) Create(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	user := &model.User{
		Username: req.Username,
		Email:    req.Email,
		Status:   1,
	}

	if err := ctrl.service.User.Create(c.Request.Context(), user); err != nil {
		writeUserError(c, err)
		return
	}

	response.Success(c, user)
}

// Get gets a user by ID
func (ctrl *UserController) Get(c *gin.Context) {
	var req IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	user, err := ctrl.service.User.GetByID(c.Request.Context(), req.ID)
	if err != nil {
		writeUserError(c, err)
		return
	}

	response.Success(c, user)
}

// Update updates a user
func (ctrl *UserController) Update(c *gin.Context) {
	var req UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}

	user, err := ctrl.service.User.GetByID(c.Request.Context(), req.ID)
	if err != nil {
		writeUserError(c, err)
		return
	}

	if req.Username != "" {
		user.Username = req.Username
	}
	if req.Email != "" {
		user.Email = req.Email
	}
	if req.Status != nil {
		user.Status = *req.Status
	}

	if err := ctrl.service.User.Update(c.Request.Context(), user); err != nil {
		writeUserError(c, err)
		return
	}

	response.Success(c, user)
}

// Delete deletes a user
func (ctrl *UserController) Delete(c *gin.Context) {
	var req IDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "invalid user id")
		return
	}

	if err := ctrl.service.User.Delete(c.Request.Context(), req.ID); err != nil {
		writeUserError(c, err)
		return
	}

	response.Success(c, nil)
}

// List lists users with pagination
func (ctrl *UserController) List(c *gin.Context) {
	var req ListRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 {
		req.PageSize = 20
	}

	users, total, err := ctrl.service.User.List(c.Request.Context(), req.Page, req.PageSize)
	if err != nil {
		writeUserError(c, err)
		return
	}

	response.Success(c, response.PageData{List: users, Total: total, Page: req.Page, PageSize: req.PageSize})
}

func writeUserError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrUserExists) {
		response.Error(c, response.CodeAlreadyExists, service.ErrUserExists.Error())
		return
	}
	response.FailLookup(c, err, service.ErrUserNotFound)
}
