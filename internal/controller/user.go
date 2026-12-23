package controller

import (
	"errors"

	"github.com/gin-gonic/gin"
	"go-start-layout-mvc/internal/dto"
	"go-start-layout-mvc/internal/service"
	"go-start-layout-mvc/pkg/httpx/response"
)

// UserController represents the user controller
type UserController struct {
	service *service.UserService
}

// NewUserController creates a new user controller instance
func NewUserController(svc *service.UserService) *UserController {
	return &UserController{service: svc}
}

func (ctrl *UserController) Create(c *gin.Context) {
	var req dto.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	resp, err := ctrl.service.Create(c.Request.Context(), &req)
	if err != nil {
		writeUserError(c, err)
		return
	}
	response.Success(c, resp)
}

func (ctrl *UserController) Get(c *gin.Context) {
	var req dto.UserIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	resp, err := ctrl.service.Get(c.Request.Context(), &req)
	if err != nil {
		writeUserError(c, err)
		return
	}
	response.Success(c, resp)
}

func (ctrl *UserController) Update(c *gin.Context) {
	var req dto.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	resp, err := ctrl.service.Update(c.Request.Context(), &req)
	if err != nil {
		writeUserError(c, err)
		return
	}
	response.Success(c, resp)
}

func (ctrl *UserController) Delete(c *gin.Context) {
	var req dto.UserIDRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	if err := ctrl.service.Delete(c.Request.Context(), req.ID); err != nil {
		writeUserError(c, err)
		return
	}
	response.Success(c, nil)
}

func (ctrl *UserController) List(c *gin.Context) {
	var req dto.ListUsersRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "参数错误")
		return
	}
	resp, err := ctrl.service.List(c.Request.Context(), &req)
	if err != nil {
		writeUserError(c, err)
		return
	}
	response.Success(c, resp)
}

func writeUserError(c *gin.Context, err error) {
	if errors.Is(err, service.ErrUserExists) {
		response.Error(c, response.CodeAlreadyExists, service.ErrUserExists.Error())
		return
	}
	response.FailLookup(c, err, service.ErrUserNotFound)
}
