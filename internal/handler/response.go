package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Fail 统一错误响应，结构为 {"error": msg}
// 集中管理错误返回结构，避免各处理器重复书写 gin.H{"error": ...}
func Fail(c *gin.Context, code int, msg string) {
	c.JSON(code, gin.H{"error": msg})
}

// BindFail 参数绑定错误响应，固定返回 400 并附原始错误
func BindFail(c *gin.Context, err error) {
	c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数不合法: " + err.Error()})
}

// OK 统一成功响应（HTTP 200），直接透传数据载荷
func OK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, data)
}

// CreatedOK 统一资源创建成功响应（HTTP 201）
func CreatedOK(c *gin.Context, data interface{}) {
	c.JSON(http.StatusCreated, data)
}
