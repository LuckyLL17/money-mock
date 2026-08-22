package model

import (
	"time"

	"gorm.io/gorm"
)

// User 用户模型，用于登录注册与体系归属管理
type User struct {
	ID           uint           `gorm:"primaryKey" json:"id"`
	Username     string         `gorm:"size:50;uniqueIndex;not null" json:"username"`
	Email        string         `gorm:"size:120;uniqueIndex;not null" json:"email"`
	PasswordHash string         `gorm:"size:120;not null" json:"-"`
	Role         string         `gorm:"size:20;default:'user'" json:"role"`
	CreatedAt    time.Time      `json:"created_at"`
	UpdatedAt    time.Time      `json:"updated_at"`
	DeletedAt    gorm.DeletedAt `gorm:"index" json:"-"`
}

// TableName 显式指定表名，避免复数化歧义
func (User) TableName() string {
	return "users"
}

// IsAdmin 判断是否为管理员角色
func (u *User) IsAdmin() bool {
	return u.Role == "admin"
}

// UserRegisterRequest 注册请求结构
type UserRegisterRequest struct {
	Username string `json:"username" binding:"required,min=3,max=50"`
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=64"`
}

// UserLoginRequest 登录请求结构
type UserLoginRequest struct {
	Account  string `json:"account" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// AuthResponse 鉴权响应，包含用户基本信息与访问令牌
type AuthResponse struct {
	Token string `json:"token"`
	User  struct {
		ID       uint   `json:"id"`
		Username string `json:"username"`
		Email    string `json:"email"`
		Role     string `json:"role"`
	} `json:"user"`
}

// ToAuthResponse 根据用户信息与令牌构造响应
func ToAuthResponse(u *User, token string) AuthResponse {
	resp := AuthResponse{Token: token}
	resp.User.ID = u.ID
	resp.User.Username = u.Username
	resp.User.Email = u.Email
	resp.User.Role = u.Role
	return resp
}
