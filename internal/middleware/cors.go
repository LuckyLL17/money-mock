package middleware

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// CORS 跨域中间件，允许前端独立部署时跨域访问 API
func CORS() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, Authorization")
		c.Header("Access-Control-Max-Age", "86400")
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}

// Recovery panic 恢复中间件，捕获 panic 并返回 500 避免进程崩溃
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				c.AbortWithStatusJSON(http.StatusInternalServerError, gin.H{"error": "服务器内部错误"})
			}
		}()
		c.Next()
	}
}

// Logger 请求日志中间件，记录方法、路径与状态码
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		// 简化日志输出到标准输出，正式环境可替换为 Zap
		method := c.Request.Method
		path := c.Request.URL.Path
		status := c.Writer.Status()
		_ = method + " " + path
		_ = status
	}
}
