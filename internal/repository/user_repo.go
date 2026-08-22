package repository

import (
	"errors"
	"fmt"

	"currency-generator/internal/model"

	"gorm.io/gorm"
)

// ErrUserNotFound 用户未找到错误
var ErrUserNotFound = errors.New("user not found")

// UserRepo 用户数据访问对象，封装与用户表的所有交互
type UserRepo struct {
	db *gorm.DB
}

// NewUserRepo 构造用户仓储实例
func NewUserRepo(db *gorm.DB) *UserRepo {
	return &UserRepo{db: db}
}

// Create 创建用户记录
func (r *UserRepo) Create(u *model.User) error {
	if err := r.db.Create(u).Error; err != nil {
		return fmt.Errorf("写入用户失败: %v", err)
	}
	return nil
}

// FindByID 根据主键查询用户
func (r *UserRepo) FindByID(id uint) (*model.User, error) {
	var u model.User
	if err := r.db.First(&u, id).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// FindByAccount 根据用户名或邮箱查询用户，用于登录场景
func (r *UserRepo) FindByAccount(account string) (*model.User, error) {
	var u model.User
	err := r.db.Where("username = ? OR email = ?", account, account).First(&u).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrUserNotFound
		}
		return nil, err
	}
	return &u, nil
}

// ExistsByAccount 检查用户名或邮箱是否已被占用
func (r *UserRepo) ExistsByAccount(username, email string) (bool, error) {
	var count int64
	err := r.db.Model(&model.User{}).
		Where("username = ? OR email = ?", username, email).
		Count(&count).Error
	return count > 0, err
}

// CountAll 统计用户总数，用于判断是否首个注册用户（首位设为管理员）
func (r *UserRepo) CountAll() (int64, error) {
	var count int64
	err := r.db.Model(&model.User{}).Count(&count).Error
	return count, err
}

// Update 更新用户记录
func (r *UserRepo) Update(u *model.User) error {
	return r.db.Save(u).Error
}
