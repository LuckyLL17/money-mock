package service

import (
	"errors"
	"fmt"

	"currency-generator/internal/model"
	"currency-generator/internal/repository"
)

// ErrInvalidCivilization 文明风格不合法错误
var ErrInvalidCivilization = errors.New("unsupported civilization")

// CurrencyService 货币体系业务服务，协调生成器与仓储完成 CRUD 与局部刷新
type CurrencyService struct {
	repo *repository.SystemRepo
	gen  *Generator
}

// NewCurrencyService 构造货币服务实例
func NewCurrencyService(repo *repository.SystemRepo, gen *Generator) *CurrencyService {
	return &CurrencyService{repo: repo, gen: gen}
}

// Generate 为指定用户生成完整体系并落库
func (s *CurrencyService) Generate(userID uint, req *model.SystemGenerateRequest) (*model.CurrencySystem, error) {
	if !isValidCivilization(req.Civilization) {
		return nil, ErrInvalidCivilization
	}
	generatorReq := *req
	generatorReq.Radix = sanitizeRadix(req.Radix)
	system := s.gen.Generate(&generatorReq)
	system.UserID = userID
	if err := s.repo.Create(system); err != nil {
		return nil, fmt.Errorf("保存体系失败: %w", err)
	}
	return s.repo.FindByID(system.ID)
}

// sanitizeRadix 将用户提交的进位制规整到安全区间 [2, 1000]。
// 极大值会让面值乘方 face *= radix 在少量层级内溢出 int64，
// 产生负数或 0 面值并污染兑换比例；过小则无进位意义。
const (
	minSafeRadix = 2
	maxSafeRadix = 1000
	defaultRadix = 10
)

func sanitizeRadix(r int64) int64 {
	if r < minSafeRadix {
		return defaultRadix
	}
	if r > maxSafeRadix {
		return maxSafeRadix
	}
	return r
}

// List 返回某用户的体系分页列表
func (s *CurrencyService) List(userID uint, page, size int) ([]model.CurrencySystem, int64, error) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 || size > 100 {
		size = 20
	}
	return s.repo.FindByUserID(userID, page, size)
}

// Get 返回体系详情，校验归属
func (s *CurrencyService) Get(userID, systemID uint) (*model.CurrencySystem, error) {
	if err := s.repo.EnsureOwner(systemID, userID); err != nil {
		return nil, err
	}
	return s.repo.FindByID(systemID)
}

// Update 编辑体系主表字段
func (s *CurrencyService) Update(userID, systemID uint, req *model.SystemUpdateRequest) error {
	if err := s.repo.EnsureOwner(systemID, userID); err != nil {
		return err
	}
	system, err := s.repo.FindByID(systemID)
	if err != nil {
		return err
	}
	if req.Name != nil {
		system.Name = *req.Name
	}
	if req.Description != nil {
		system.Description = *req.Description
	}
	return s.repo.Update(system)
}

// Delete 删除体系
func (s *CurrencyService) Delete(userID, systemID uint) error {
	if err := s.repo.EnsureOwner(systemID, userID); err != nil {
		return err
	}
	return s.repo.Delete(systemID)
}

// Regenerate 局部重新生成指定章节，尊重已锁定字段
func (s *CurrencyService) Regenerate(userID, systemID uint, req *model.RegenerateRequest) (*model.CurrencySystem, error) {
	if err := s.repo.EnsureOwner(systemID, userID); err != nil {
		return nil, err
	}
	system, err := s.repo.FindByID(systemID)
	if err != nil {
		return nil, err
	}
	for _, section := range req.Sections {
		if isLocked(system.LockedFields, section) {
			continue // 锁定字段不重生成
		}
		items, err := s.gen.GenerateSection(system.Civilization, section, system.Radix)
		if err != nil {
			return nil, fmt.Errorf("重生成 %s 失败: %w", section, err)
		}
		switch v := items.(type) {
		case []model.Currency:
			for i := range v {
				v[i].SystemID = systemID
			}
			if err := s.repo.ReplaceSection(systemID, "currencies", v); err != nil {
				return nil, err
			}
		case []model.Product:
			for i := range v {
				v[i].SystemID = systemID
			}
			if err := s.repo.ReplaceSection(systemID, "products", v); err != nil {
				return nil, err
			}
		case []model.ServiceItem:
			for i := range v {
				v[i].SystemID = systemID
			}
			if err := s.repo.ReplaceSection(systemID, "services", v); err != nil {
				return nil, err
			}
		case []model.Wage:
			for i := range v {
				v[i].SystemID = systemID
			}
			if err := s.repo.ReplaceSection(systemID, "wages", v); err != nil {
				return nil, err
			}
		case []model.RealEstate:
			for i := range v {
				v[i].SystemID = systemID
			}
			if err := s.repo.ReplaceSection(systemID, "real_estate", v); err != nil {
				return nil, err
			}
		case []model.EconomicEvent:
			for i := range v {
				v[i].SystemID = systemID
			}
			if err := s.repo.ReplaceSection(systemID, "economic_events", v); err != nil {
				return nil, err
			}
		case []model.BlackMarketItem:
			for i := range v {
				v[i].SystemID = systemID
			}
			if err := s.repo.ReplaceSection(systemID, "black_market", v); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("不支持的章节类型: %T", v)
		}
	}
	return s.repo.FindByID(systemID)
}

// UpdateLockedFields 更新锁定字段列表
func (s *CurrencyService) UpdateLockedFields(userID, systemID uint, locked []string) error {
	if err := s.repo.EnsureOwner(systemID, userID); err != nil {
		return err
	}
	return s.repo.UpdateLockedFields(systemID, locked)
}

// isValidCivilization 校验文明风格合法性
func isValidCivilization(c string) bool {
	for _, v := range model.SupportedCivilizations {
		if v == c {
			return true
		}
	}
	return false
}

// isLocked 判断某章节是否在锁定集合内
func isLocked(locked []string, section string) bool {
	for _, v := range locked {
		if v == section {
			return true
		}
	}
	return false
}
