package middleware

import (
	"net/http"
	"strings"

	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// Auth 认证中间件，从 Authorization 头解析 Bearer Token 并注入用户身份
func Auth(authSvc *service.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "缺少鉴权信息"})
			return
		}
		token, ok := extractBearer(header)
		if !ok {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "鉴权格式非法"})
			return
		}
		userID, role, err := authSvc.ParseToken(token)
		if err != nil {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "令牌无效或已过期"})
			return
		}
		c.Set("ownerID", userID)
		c.Set("role", role)
		c.Next()
	}
}

// extractBearer 从 Authorization 头提取令牌字符串
func extractBearer(header string) (string, bool) {
	const prefix = "Bearer "
	if !strings.HasPrefix(header, prefix) {
		return "", false
	}
	token := strings.TrimSpace(header[len(prefix):])
	if token == "" {
		return "", false
	}
	return token, true
}

// RequireRole 角色校验中间件，仅允许特定角色通过
func RequireRole(roles ...string) gin.HandlerFunc {
	allow := make(map[string]struct{}, len(roles))
	for _, r := range roles {
		allow[r] = struct{}{}
	}
	return func(c *gin.Context) {
		role, ok := c.Get("role")
		if !ok {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "无角色信息"})
			return
		}
		roleStr, _ := role.(string)
		if _, ok2 := allow[roleStr]; !ok2 {
			c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "权限不足"})
			return
		}
		c.Next()
	}
}
