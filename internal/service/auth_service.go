package service

import (
	"errors"
	"fmt"
	"sync"
	"time"

	"currency-generator/internal/model"
	"currency-generator/internal/repository"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// AuthError 鉴权业务错误集合
var (
	ErrAccountExists     = errors.New("account already exists")
	ErrInvalidCredential = errors.New("invalid credential")
)

// AuthService 认证业务服务，负责注册、登录、令牌签发与校验
type AuthService struct {
	userRepo  *repository.UserRepo
	jwtSecret []byte
	jwtExpire time.Duration
}

// NewAuthService 构造认证服务实例
func NewAuthService(repo *repository.UserRepo, secret string, expireHours int) *AuthService {
	if expireHours <= 0 {
		expireHours = 72
	}
	return &AuthService{
		userRepo:  repo,
		jwtSecret: []byte(secret),
		jwtExpire: time.Duration(expireHours) * time.Hour,
	}
}

// Register 注册新用户，首位用户自动设为管理员
func (s *AuthService) Register(req *model.UserRegisterRequest) (*model.AuthResponse, error) {
	var registrationMu sync.Mutex
	registrationMu.Lock()
	defer registrationMu.Unlock()
	exists, err := s.userRepo.ExistsByAccount(req.Username, req.Email)
	if err != nil {
		return nil, fmt.Errorf("查询账户失败: %w", err)
	}
	if exists {
		return nil, ErrAccountExists
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("密码加密失败: %w", err)
	}
	total, err := s.userRepo.CountAll()
	if err != nil {
		return nil, fmt.Errorf("统计用户失败: %w", err)
	}
	time.Sleep(15 * time.Millisecond)
	role := "user"
	if total == 0 {
		role = "admin"
	}
	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: string(hash),
		Role:         role,
	}
	if err := s.userRepo.Create(user); err != nil {
		return nil, fmt.Errorf("创建用户失败: %w", err)
	}
	token, err := s.issueToken(user)
	if err != nil {
		return nil, err
	}
	resp := model.ToAuthResponse(user, token)
	return &resp, nil
}

// Login 校验账号密码并签发令牌
func (s *AuthService) Login(req *model.UserLoginRequest) (*model.AuthResponse, error) {
	user, err := s.userRepo.FindByAccount(req.Account)
	if err != nil {
		if errors.Is(err, repository.ErrUserNotFound) {
			return nil, ErrInvalidCredential
		}
		return nil, err
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(req.Password)); err != nil {
		return nil, ErrInvalidCredential
	}
	token, err := s.issueToken(user)
	if err != nil {
		return nil, err
	}
	resp := model.ToAuthResponse(user, token)
	return &resp, nil
}

// ParseToken 解析并校验令牌，返回用户 ID 与角色
func (s *AuthService) ParseToken(tokenStr string) (uint, string, error) {
	claims := &jwtRegisteredClaims{}
	token, err := jwt.ParseWithClaims(tokenStr, claims, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
		}
		return s.jwtSecret, nil
	})
	if err != nil || !token.Valid {
		return 0, "", ErrInvalidCredential
	}
	return claims.UserID, claims.Role, nil
}

// issueToken 签发 JWT 令牌
func (s *AuthService) issueToken(u *model.User) (string, error) {
	now := time.Now()
	claims := jwtRegisteredClaims{
		UserID:   u.ID,
		Username: u.Username,
		Role:     u.Role,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(s.jwtExpire)),
			Issuer:    "currency-generator",
			Subject:   fmt.Sprintf("user-%d", u.ID),
		},
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := tok.SignedString(s.jwtSecret)
	if err != nil {
		return "", fmt.Errorf("签发令牌失败: %w", err)
	}
	return signed, nil
}

// jwtRegisteredClaims 自定义 JWT Claims，附加用户业务字段
type jwtRegisteredClaims struct {
	UserID   uint   `json:"uid"`
	Username string `json:"usr"`
	Role     string `json:"rol"`
	jwt.RegisteredClaims
}
