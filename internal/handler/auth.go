package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"

	"quickfs/internal/middleware"
	"quickfs/internal/model"
	"quickfs/internal/repository"
)

// AuthHandler 认证处理器
type AuthHandler struct {
	repo repository.Repository
}

// NewAuthHandler 创建认证处理器
func NewAuthHandler(repo repository.Repository) *AuthHandler {
	return &AuthHandler{repo: repo}
}

// Login 用户登录
// @Summary 用户登录
// @Description 使用用户名和密码登录，返回会话 Token
// @Tags auth
// @Accept json
// @Produce json
// @Param login body model.LoginRequest true "登录信息"
// @Success 200 {object} model.StandardResponse{data=model.LoginResponse}
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondBadRequest(c, "请求无效: "+err.Error())
		return
	}

	// 查找用户
	user, err := h.repo.GetUserByUsername(req.Username)
	if err != nil {
		middleware.Logger.Error("failed to get user", zap.Error(err))
		RespondServerError(c, "登录失败")
		return
	}

	if user == nil {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	if !user.IsActive {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "账户已禁用")
		return
	}

	// 验证密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "用户名或密码错误")
		return
	}

	// 清理过期会话
	h.repo.DeleteExpiredSessions()

	// 创建会话
	session := &model.Session{
		ID:        uuid.New().String(),
		UserID:    user.ID,
		Username:  user.Username,
		IsAdmin:   user.IsAdmin,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(24 * time.Hour), // 24小时过期
	}

	if err := h.repo.InsertSession(session); err != nil {
		middleware.Logger.Error("failed to create session", zap.Error(err))
		RespondServerError(c, "登录失败")
		return
	}

	middleware.Logger.Info("user logged in",
		zap.String("username", user.Username),
		zap.String("session_id", session.ID),
	)

	RespondSuccess(c, http.StatusOK, model.LoginResponse{
		Token:     session.ID,
		Username:  user.Username,
		IsAdmin:   user.IsAdmin,
		ExpiresAt: session.ExpiresAt,
	})
}

// Logout 用户登出
// @Summary 用户登出
// @Description 注销当前会话
// @Tags auth
// @Produce json
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse
// @Router /api/v1/auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	sessionID := c.GetHeader("Authorization")
	if len(sessionID) > 7 && sessionID[:7] == "Bearer " {
		sessionID = sessionID[7:]
	}

	if sessionID != "" {
		if err := h.repo.DeleteSession(sessionID); err != nil {
			middleware.Logger.Warn("failed to delete session", zap.Error(err))
		}
	}

	RespondSuccess(c, http.StatusOK, gin.H{"message": "已登出"})
}

// GetCurrentUser 获取当前用户信息
// @Summary 获取当前用户信息
// @Description 获取当前登录用户的信息
// @Tags auth
// @Produce json
// @Param Authorization header string true "Bearer Token"
// @Success 200 {object} model.StandardResponse{data=map[string]interface{}}
// @Router /api/v1/auth/me [get]
func (h *AuthHandler) GetCurrentUser(c *gin.Context) {
	// 从上下文中获取用户信息（由 SessionAuthMiddleware 设置）
	userID, exists := c.Get("user_id")
	if !exists {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "未认证")
		return
	}

	username, _ := c.Get("username")
	isAdmin, _ := c.Get("is_admin")

	RespondSuccess(c, http.StatusOK, gin.H{
		"user_id":  userID,
		"username": username,
		"is_admin": isAdmin,
	})
}

// ChangePassword 修改密码
// @Summary 修改密码
// @Description 修改当前用户密码
// @Tags auth
// @Accept json
// @Produce json
// @Param Authorization header string true "Bearer Token"
// @Param password body model.ChangePasswordRequest true "密码信息"
// @Success 200 {object} model.StandardResponse
// @Failure 400 {object} model.StandardResponse{error=model.ErrorDetail}
// @Failure 401 {object} model.StandardResponse{error=model.ErrorDetail}
// @Router /api/v1/auth/password [put]
func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, exists := c.Get("user_id")
	if !exists {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "未认证")
		return
	}

	var req model.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		RespondBadRequest(c, "请求无效: "+err.Error())
		return
	}

	// 获取用户
	user, err := h.repo.GetUserByID(userID.(int64))
	if err != nil {
		middleware.Logger.Error("failed to get user", zap.Error(err))
		RespondServerError(c, "修改密码失败")
		return
	}

	if user == nil {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "用户不存在")
		return
	}

	// 验证旧密码
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.OldPassword)); err != nil {
		RespondErrorWithStatus(c, http.StatusUnauthorized, "原密码错误")
		return
	}

	// 加密新密码
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.NewPassword), bcrypt.DefaultCost)
	if err != nil {
		middleware.Logger.Error("failed to hash password", zap.Error(err))
		RespondServerError(c, "修改密码失败")
		return
	}

	// 更新密码
	user.Password = string(hashedPassword)
	if err := h.repo.UpdateUser(user); err != nil {
		middleware.Logger.Error("failed to update user", zap.Error(err))
		RespondServerError(c, "修改密码失败")
		return
	}

	middleware.Logger.Info("password changed", zap.String("username", user.Username))
	RespondSuccess(c, http.StatusOK, gin.H{"message": "密码修改成功"})
}

// RespondErrorWithStatus 返回指定状态码的错误响应
func RespondErrorWithStatus(c *gin.Context, status int, message string) {
	c.JSON(status, model.StandardResponse{
		Error: &model.ErrorDetail{
			Code:    status,
			Message: message,
		},
	})
}
