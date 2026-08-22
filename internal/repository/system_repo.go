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
	return r.db.Save(s).Error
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

// Delete 硬删除体系及其全部关联数据。
//
// 生命周期契约：体系被删除后，其货币、兑换关系、商品、服务、工资、房产、经济
// 事件、黑市条目必须同步消失，不得作为孤立记录残留于库中——否则会在后续生成
// 同 ID 体系时被误读为新体系数据，或在外部复用数据库时污染查询结果。
//
// 本方法在单一事务内按 system_id 清除所有子表再删除主表，提交即整体生效，任一
// 子表失败则整体回滚，绝不留下"主表已删、子表残留"的半删除状态。这是可靠的
// 持久化方案：删除完成后立即保证无残留，无需在查询层做过滤补偿。
//
// 三层防线协同：本方法为应用层显式级联（主防线）；模型 constraint:OnDelete:CASCADE
// 声明契约；bootstrap 以 _foreign_keys=on 连接并在 AutoMigrate 落库 ON DELETE
// CASCADE 约束作为 DB 层兜底。应用层显式删除不依赖外键是否启用，因此即便未来
// 外键被关闭或迁移到不强制外键的驱动，删除仍正确无残留。
func (r *SystemRepo) Delete(id uint) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		// 先删除全部子表，再删除主表。子表优先删除可避免主表被删后子表清理
		// 失败导致更难恢复的半删除状态。
		childModels := []interface{}{
			&model.Currency{},
			&model.ExchangeRate{},
			&model.Product{},
			&model.ServiceItem{},
			&model.Wage{},
			&model.RealEstate{},
			&model.EconomicEvent{},
			&model.BlackMarketItem{},
		}
		for _, m := range childModels {
			if err := tx.Where("system_id = ?", id).Delete(m).Error; err != nil {
				return err
			}
		}
		// 主表使用 Unscoped 硬删除，与子表保持一致的永久删除语义，
		// 避免 GORM 软删除（DeletedAt）下主表被标记删除但物理残留、
		// 而子表因无软删除字段保持物理存在的语义错配。
		return tx.Unscoped().Delete(&model.CurrencySystem{}, id).Error
	})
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
