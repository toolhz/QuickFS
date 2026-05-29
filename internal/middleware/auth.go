package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	"quickfs/internal/config"
	"quickfs/internal/repository"
)

// TokenValidator Token 验证器接口
type TokenValidator interface {
	ValidateToken(token string) (bool, error)
}

// AuthMiddleware Token 验证中间件
func AuthMiddleware(validator TokenValidator) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 如果不要求 Token 验证，直接放行
		if !config.AppCfg.Auth.RequireToken {
			c.Next()
			return
		}

		// 从 Header 获取 Token
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    2001,
					"message": "缺少授权头",
				},
			})
			return
		}

		// 解析 Bearer Token
		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    2002,
					"message": "无效的授权格式，期望 \"Bearer <token>\"",
				},
			})
			return
		}

		token := parts[1]
		if token == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    2003,
					"message": "Token 为空",
				},
			})
			return
		}

		// 验证 Token
		valid, err := validator.ValidateToken(token)
		if err != nil {
			Logger.Error("token validation error", zap.Error(err))
			c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{
				"error": gin.H{
					"code":    2004,
					"message": "Token 验证失败",
				},
			})
			return
		}

		if !valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{
				"error": gin.H{
					"code":    2005,
					"message": "无效或已过期的 Token",
				},
			})
			return
		}

		c.Next()
	}
}

// ConfigTokenValidator 配置文件 Token 验证器（用于预配置的 Token）
type ConfigTokenValidator struct {
	tokens map[string]bool
}

// NewConfigTokenValidator 创建配置文件 Token 验证器
func NewConfigTokenValidator() *ConfigTokenValidator {
	tokens := make(map[string]bool)
	for _, t := range config.AppCfg.Auth.Tokens {
		tokens[t] = true
	}
	return &ConfigTokenValidator{tokens: tokens}
}

func (v *ConfigTokenValidator) ValidateToken(token string) (bool, error) {
	return v.tokens[token], nil
}

// RepositoryTokenValidator 数据库 Token 验证器
type RepositoryTokenValidator struct {
	repo repository.TokenRepository
}

// NewRepositoryTokenValidator 创建数据库 Token 验证器
func NewRepositoryTokenValidator(repo repository.TokenRepository) *RepositoryTokenValidator {
	return &RepositoryTokenValidator{repo: repo}
}

func (v *RepositoryTokenValidator) ValidateToken(token string) (bool, error) {
	return v.repo.ValidateToken(token)
}

// CompositeTokenValidator 组合验证器（同时检查配置文件和数据库）
type CompositeTokenValidator struct {
	configValidator *ConfigTokenValidator
	repoValidator   *RepositoryTokenValidator
}

// NewCompositeTokenValidator 创建组合验证器
func NewCompositeTokenValidator(repo repository.TokenRepository) *CompositeTokenValidator {
	return &CompositeTokenValidator{
		configValidator: NewConfigTokenValidator(),
		repoValidator:   NewRepositoryTokenValidator(repo),
	}
}

func (v *CompositeTokenValidator) ValidateToken(token string) (bool, error) {
	// 先检查配置文件中的 Token
	if valid, _ := v.configValidator.ValidateToken(token); valid {
		return true, nil
	}
	// 再检查数据库中的 Token
	return v.repoValidator.ValidateToken(token)
}
