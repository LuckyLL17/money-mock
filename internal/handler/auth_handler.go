package handler

import (
	"errors"
	"net/http"

	"currency-generator/internal/model"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// AuthHandler 认证 HTTP 处理器，对接注册与登录路由
type AuthHandler struct {
	svc *service.AuthService
}

// NewAuthHandler 构造认证处理器实例
func NewAuthHandler(svc *service.AuthService) *AuthHandler {
	return &AuthHandler{svc: svc}
}

// Register 处理用户注册请求
// POST /api/v1/auth/register
func (h *AuthHandler) Register(c *gin.Context) {
	var req model.UserRegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BindFail(c, err)
		return
	}
	resp, err := h.svc.Register(&req)
	if err != nil {
		if errors.Is(err, service.ErrAccountExists) {
			Fail(c, http.StatusConflict, "用户名或邮箱已被注册")
			return
		}
		Fail(c, http.StatusInternalServerError, "注册失败: "+err.Error())
		return
	}
	CreatedOK(c, resp)
}

// Login 处理用户登录请求
// POST /api/v1/auth/login
func (h *AuthHandler) Login(c *gin.Context) {
	var req model.UserLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		BindFail(c, err)
		return
	}
	resp, err := h.svc.Login(&req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCredential) {
			Fail(c, http.StatusUnauthorized, "账号或密码错误")
			return
		}
		Fail(c, http.StatusInternalServerError, "登录失败: "+err.Error())
		return
	}
	OK(c, resp)
}

// Profile 返回当前登录用户信息
// GET /api/v1/auth/profile
func (h *AuthHandler) Profile(c *gin.Context) {
	userID, _ := c.Get("userID")
	role, _ := c.Get("role")
	OK(c, gin.H{
		"user_id": userID,
		"role":    role,
	})
}
