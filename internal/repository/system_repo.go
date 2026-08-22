package repository

import (
	"errors"

	"currency-generator/internal/model"

	"gorm.io/gorm"
)

// ErrSystemNotFound 体系未找到错误
var ErrSystemNotFound = errors.New("currency system not found")

// SystemRepo 货币体系数据访问对象，封装体系及其关联表的持久化操作
type SystemRepo struct {
	db *gorm.DB
}

// NewSystemRepo 构造体系仓储实例
func NewSystemRepo(db *gorm.DB) *SystemRepo {
	return &SystemRepo{db: db}
}

// Create 事务性创建体系及其所有关联数据
func (r *SystemRepo) Create(s *model.CurrencySystem) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}
		return nil
	})
}

// FindByID 根据主键加载体系及其全部关联表
func (r *SystemRepo) FindByID(id uint) (*model.CurrencySystem, error) {
	var s model.CurrencySystem
	err := r.db.
		Preload("Currencies").
		Preload("ExchangeRates").
		Preload("Products").
		Preload("Services").
		Preload("Wages").
		Preload("RealEstate").
		Preload("EconomicEvents").
		Preload("BlackMarket").
		First(&s, id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrSystemNotFound
		}
		return nil, err
	}
	return &s, nil
}

// FindByUserID 分页查询某用户的体系列表，仅返回摘要不含关联表
func (r *SystemRepo) FindByUserID(userID uint, page, size int) ([]model.CurrencySystem, int64, error) {
	var systems []model.CurrencySystem
	var total int64
	q := r.db.Model(&model.CurrencySystem{}).Where("user_id = ?", userID)
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if page > 0 && size > 0 {
		q = q.Offset((page - 1) * size).Limit(size)
	}
	if err := q.Order("updated_at DESC").Find(&systems).Error; err != nil {
		return nil, 0, err
	}
	return systems, total, nil
}

// Update 更新体系主表字段（不含关联表）
func (r *SystemRepo) Update(s *model.CurrencySystem) error {
	return r.db.Model(&model.CurrencySystem{}).
		Where("id = ?", s.ID).
		Select("name", "description").
		Updates(s).Error
}

// UpdateLockedFields 仅更新锁定字段，保留其余字段
func (r *SystemRepo) UpdateLockedFields(id uint, locked []string) error {
	return r.db.Model(&model.CurrencySystem{}).
		Where("id = ?", id).
		Update("locked_fields", locked).Error
}

// ReplaceSection 在事务中删除指定分类的关联数据并写入新数据
func (r *SystemRepo) ReplaceSection(systemID uint, section string, items interface{}) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		switch section {
		case "currencies":
			if err := tx.Where("system_id = ?", systemID).Delete(&model.Currency{}).Error; err != nil {
				return err
			}
		case "products":
			if err := tx.Where("system_id = ?", systemID).Delete(&model.Product{}).Error; err != nil {
				return err
			}
		case "services":
			if err := tx.Where("system_id = ?", systemID).Delete(&model.ServiceItem{}).Error; err != nil {
				return err
			}
		case "wages":
			if err := tx.Where("system_id = ?", systemID).Delete(&model.Wage{}).Error; err != nil {
				return err
			}
		case "real_estate":
			if err := tx.Where("system_id = ?", systemID).Delete(&model.RealEstate{}).Error; err != nil {
				return err
			}
		case "economic_events":
			if err := tx.Where("system_id = ?", systemID).Delete(&model.EconomicEvent{}).Error; err != nil {
				return err
			}
		case "black_market":
			if err := tx.Where("system_id = ?", systemID).Delete(&model.BlackMarketItem{}).Error; err != nil {
				return err
			}
		default:
			return errors.New("unsupported section: " + section)
		}
		if items != nil {
			return tx.Create(items).Error
		}
		return nil
	})
}

// Delete 软删除体系（级联关联表通过外键约束自动处理）
func (r *SystemRepo) Delete(id uint) error {
	return r.db.Delete(&model.CurrencySystem{}, id).Error
}

// EnsureOwner 校验体系归属用户，避免越权操作
func (r *SystemRepo) EnsureOwner(systemID, userID uint) error {
	var count int64
	err := r.db.Model(&model.CurrencySystem{}).
		Where("id = ? AND user_id = ?", systemID, userID).
		Count(&count).Error
	if err != nil {
		return err
	}
	if count == 0 {
		return ErrSystemNotFound
	}
	return nil
}
