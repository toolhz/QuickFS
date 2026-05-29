package handler

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"quickfs/internal/middleware"
	"quickfs/internal/model"
	"quickfs/internal/repository"
)

// UserHandler 用户管理处理器
type UserHandler struct {
	repo repository.Repository
}

// NewUserHandler 创建用户管理处理器
func NewUserHandler(repo repository.Repository) *UserHandler {
	return &UserHandler{repo: repo}
}

// ListUsers 获取用户列表
// @Summary 获取用户列表
// @Description 获取所有用户列表
// @Tags users
// @Produce json
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse{data=[]model.User}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/users [get]
func (h *UserHandler) ListUsers(c *gin.Context) {
	users, err := h.repo.ListUsers()
	if err != nil {
		middleware.Logger.Error("failed to get users", zap.Error(err))
		RespondServerError(c, "获取用户列表失败")
		return
	}

	// 隐藏密码
	for i := range users {
		users[i].Password = "***"
	}

	RespondSuccess(c, http.StatusOK, users)
}

// GetUser 获取单个用户
// @Summary 获取用户信息
// @Description 根据ID获取用户信息
// @Tags users
// @Produce json
// @Param id path int true "用户ID"
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse{data=model.User}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/users/{id} [get]
func (h *UserHandler) GetUser(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		RespondBadRequest(c, "无效的用户ID")
		return
	}

	user, err := h.repo.GetUserByID(id)
	if err != nil {
		middleware.Logger.Error("failed to get user", zap.Error(err))
		RespondServerError(c, "获取用户失败")
		return
	}

	if user == nil {
		RespondNotFound(c, "用户不存在")
		return
	}

	user.Password = "***"
	RespondSuccess(c, http.StatusOK, user)
}

// CreateUser 创建用户
// @Summary 创建用户
// @Description 创建新用户
// @Tags users
// @Accept json
// @Produce json
// @Param user body model.CreateUserRequest true "用户信息"
// @Param Authorization header string true "Bearer Token"
// @Success 201 {object} model.StandardResponse{data=model.User}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/users [post]
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req model.CreateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondBadRequest(c, "请求体无效: "+err.Error())
		return
	}

	if req.Username == "" {
		RespondBadRequest(c, "用户名不能为空")
		return
	}

	if req.Password == "" {
		RespondBadRequest(c, "密码不能为空")
		return
	}

	// 检查用户名是否已存在
	existingUser, err := h.repo.GetUserByUsername(req.Username)
	if err != nil {
		middleware.Logger.Error("failed to check user", zap.Error(err))
		RespondServerError(c, "创建用户失败")
		return
	}

	if existingUser != nil {
		RespondBadRequest(c, "用户名已存在")
		return
	}

	// 加密密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		middleware.Logger.Error("failed to hash password", zap.Error(err))
		RespondServerError(c, "创建用户失败")
		return
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashedPassword),
		IsAdmin:  req.IsAdmin,
		IsActive: true,
	}

	if err := h.repo.InsertUser(user); err != nil {
		middleware.Logger.Error("failed to insert user", zap.Error(err))
		RespondServerError(c, "创建用户失败")
		return
	}

	middleware.Logger.Info("user created", zap.String("username", user.Username))

	user.Password = "***"
	RespondSuccess(c, http.StatusCreated, user)
}

// UpdateUser 更新用户
// @Summary 更新用户
// @Description 更新用户信息
// @Tags users
// @Accept json
// @Produce json
// @Param id path int true "用户ID"
// @Param user body model.UpdateUserRequest true "用户信息"
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse{data=model.User}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/users/{id} [put]
func (h *UserHandler) UpdateUser(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		RespondBadRequest(c, "无效的用户ID")
		return
	}

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondBadRequest(c, "请求体无效: "+err.Error())
		return
	}

	user, err := h.repo.GetUserByID(id)
	if err != nil {
		middleware.Logger.Error("failed to get user", zap.Error(err))
		RespondServerError(c, "更新用户失败")
		return
	}

	if user == nil {
		RespondNotFound(c, "用户不存在")
		return
	}

	// 更新用户名（如果提供）
	if req.Username != "" {
		user.Username = req.Username
	}

	// 更新密码（如果提供）
	if req.Password != "" {
		hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			middleware.Logger.Error("failed to hash password", zap.Error(err))
			RespondServerError(c, "更新用户失败")
			return
		}
		user.Password = string(hashedPassword)
	}

	// 更新管理员状态（如果提供）
	if req.IsAdmin != nil {
		user.IsAdmin = *req.IsAdmin
	}

	// 更新活跃状态（如果提供）
	if req.IsActive != nil {
		user.IsActive = *req.IsActive
	}

	if err := h.repo.UpdateUser(user); err != nil {
		middleware.Logger.Error("failed to update user", zap.Error(err))
		RespondServerError(c, "更新用户失败")
		return
	}

	middleware.Logger.Info("user updated", zap.Int64("id", user.ID))

	user.Password = "***"
	RespondSuccess(c, http.StatusOK, user)
}

// DeleteUser 删除用户
// @Summary 删除用户
// @Description 删除指定用户（不能删除自己）
// @Tags users
// @Produce json
// @Param id path int true "用户ID"
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 404 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 500 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/users/{id} [delete]
func (h *UserHandler) DeleteUser(c *gin.Context) {
	var id int64
	if _, err := fmt.Sscanf(c.Param("id"), "%d", &id); err != nil {
		RespondBadRequest(c, "无效的用户ID")
		return
	}

	// 获取当前登录用户ID
	currentUserID, exists := c.Get("user_id")
	if !exists {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "未认证")
		return
	}

	// 不能删除自己
	if id == currentUserID.(int64) {
		RespondBadRequest(c, "不能删除自己")
		return
	}

	user, err := h.repo.GetUserByID(id)
	if err != nil {
		middleware.Logger.Error("failed to get user", zap.Error(err))
		RespondServerError(c, "删除用户失败")
		return
	}

	if user == nil {
		RespondNotFound(c, "用户不存在")
		return
	}

	if err := h.repo.DeleteUser(id); err != nil {
		middleware.Logger.Error("failed to delete user", zap.Error(err))
		RespondServerError(c, "删除用户失败")
		return
	}

	middleware.Logger.Info("user deleted", zap.Int64("id", id))

	RespondSuccess(c, http.StatusOK, gin.H{"message": "用户已删除"})
}
