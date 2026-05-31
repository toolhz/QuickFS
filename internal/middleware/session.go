package middleware

import (
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"quickfs/internal/config"
	"quickfs/internal/model"
	"quickfs/internal/repository"
)

// SessionAuthMiddleware 会话认证中间件
func SessionAuthMiddleware(repo repository.Repository) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 获取 Authorization header
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, model.StandardResponse{
				Error: &model.ErrorDetail{
					Code:    http.StatusUnauthorized,
					Message: "需要认证",
				},
			})
			c.Abort()
			return
		}

		// 提取 Bearer token
		var sessionID string
		if strings.HasPrefix(authHeader, "Bearer ") {
			sessionID = authHeader[7:]
		} else {
			sessionID = authHeader
		}

		if sessionID == "" {
			c.JSON(http.StatusUnauthorized, model.StandardResponse{
				Error: &model.ErrorDetail{
					Code:    http.StatusUnauthorized,
					Message: "无效的认证格式",
				},
			})
			c.Abort()
			return
		}

		// 验证会话
		session, err := repo.GetSessionByID(sessionID)
		if err != nil {
			c.JSON(http.StatusInternalServerError, model.StandardResponse{
				Error: &model.ErrorDetail{
					Code:    http.StatusInternalServerError,
					Message: "会话验证失败",
				},
			})
			c.Abort()
			return
		}

		if session == nil {
			c.JSON(http.StatusUnauthorized, model.StandardResponse{
				Error: &model.ErrorDetail{
					Code:    http.StatusUnauthorized,
					Message: "无效或已过期的会话",
				},
			})
			c.Abort()
			return
		}

		// 检查会话是否过期
		if session.ExpiresAt.Before(time.Now()) {
			// 删除过期会话
			repo.DeleteSession(sessionID)
			c.JSON(http.StatusUnauthorized, model.StandardResponse{
				Error: &model.ErrorDetail{
					Code:    http.StatusUnauthorized,
					Message: "会话已过期",
				},
			})
			c.Abort()
			return
		}

		// 自动续期：如果会话将在 2 小时内过期，则续期
		if session.ExpiresAt.Before(time.Now().Add(2 * time.Hour)) {
			session.ExpiresAt = time.Now().Add(24 * time.Hour)
			repo.UpdateSessionExpiry(sessionID, session.ExpiresAt)
		}

		// 将用户信息存入上下文
		c.Set("user_id", session.UserID)
		c.Set("username", session.Username)
		c.Set("is_admin", session.IsAdmin)
		c.Set("session_id", session.ID)

		c.Next()
	}
}

// CombinedAuthMiddleware 组合认证中间件（支持会话和Token）
func CombinedAuthMiddleware(repo repository.Repository, validator TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 如果不要求 Token 验证，直接放行
		if !config.AppCfg.Auth.RequireToken {
			c.Next()
			return
		}

		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, model.StandardResponse{
				Error: &model.ErrorDetail{
					Code:    http.StatusUnauthorized,
					Message: "authorization required",
				},
			})
			c.Abort()
			return
		}

		// 尝试会话认证
		var token string
		if strings.HasPrefix(authHeader, "Bearer ") {
			token = authHeader[7:]
		} else {
			token = authHeader
		}

		if token == "" {
			c.JSON(http.StatusUnauthorized, model.StandardResponse{
				Error: &model.ErrorDetail{
					Code:    http.StatusUnauthorized,
					Message: "invalid authorization format",
				},
			})
			c.Abort()
			return
		}

		// 先尝试会话认证
		session, err := repo.GetSessionByID(token)
		if err == nil && session != nil {
			if !session.ExpiresAt.Before(time.Now()) {
				// 会话有效
				c.Set("user_id", session.UserID)
				c.Set("username", session.Username)
				c.Set("is_admin", session.IsAdmin)
				c.Set("session_id", session.ID)
				c.Next()
				return
			} else {
				// 删除过期会话
				repo.DeleteSession(token)
			}
		}

		// 再尝试 Token 认证
		valid, err := validator.ValidateToken(token)
		if err != nil {
			Logger.Error("token validation error", zap.Error(err))
			c.JSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    2004,
					"message": "token validation failed",
				},
			})
			c.Abort()
			return
		}

		if valid {
			c.Next()
			return
		}

		// 都失败
		c.JSON(http.StatusUnauthorized, model.StandardResponse{
			Error: &model.ErrorDetail{
				Code:    http.StatusUnauthorized,
				Message: "invalid or expired credentials",
			},
		})
		c.Abort()
	}
}
