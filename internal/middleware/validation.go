package middleware

import (
	"regexp"

	"github.com/gin-gonic/gin"
)

var uuidRegex = regexp.MustCompile(`^[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12}$`)

func ValidateUUID(uuid string) bool {
	return uuidRegex.MatchString(uuid)
}

func ValidateUUIDMiddleware(paramName string) gin.HandlerFunc {
	return func(c *gin.Context) {
		uuid := c.Param(paramName)
		if uuid != "" && !ValidateUUID(uuid) {
			c.AbortWithStatusJSON(400, gin.H{
				"error": gin.H{
					"code":    1001,
					"message": "invalid UUID format",
				},
			})
			return
		}
		c.Next()
	}
}

func ValidateDirParam() gin.HandlerFunc {
	return func(c *gin.Context) {
		dir := c.Query("dir")
		if dir != "" {
			for _, char := range dir {
				if char == '.' || char == '\\' || char == '\x00' {
					c.AbortWithStatusJSON(400, gin.H{
						"error": gin.H{
							"code":    1001,
							"message": "invalid directory name",
						},
					})
					return
				}
			}
			if len(dir) > 255 {
				c.AbortWithStatusJSON(400, gin.H{
					"error": gin.H{
						"code":    1001,
						"message": "directory name too long",
					},
				})
				return
			}
		}
		c.Next()
	}
}
