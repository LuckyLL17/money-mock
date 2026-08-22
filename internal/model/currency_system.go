package model

import (
	"time"

	"gorm.io/gorm"
)

// CurrencySystem 货币体系主表，记录文明风格、进位制等宏观信息
type CurrencySystem struct {
	ID             uint              `gorm:"primaryKey" json:"id"`
	UserID         uint              `gorm:"index;not null" json:"user_id"`
	Name           string            `gorm:"size:120;not null" json:"name"`
	Civilization   string            `gorm:"size:40;not null" json:"civilization"`
	BaseUnit       string            `gorm:"size:40;not null" json:"base_unit"`
	Radix          int               `gorm:"not null" json:"radix"`
	Description    string            `gorm:"type:text" json:"description"`
	LockedFields   []string          `gorm:"type:text;serializer:json" json:"locked_fields"`
	CreatedAt      time.Time         `json:"created_at"`
	UpdatedAt      time.Time         `json:"updated_at"`
	DeletedAt      gorm.DeletedAt    `gorm:"index" json:"-"`
	// 关联表统一以 SystemID 引用主表 ID。constraint:OnDelete:CASCADE 声明生命周期
	// 契约：体系被删除时关联记录一并级联删除，杜绝孤立残留。该约束需在启用外键
	// 的连接下由 AutoMigrate 落库为 ON DELETE CASCADE；删除本身仍由仓储层显式事务
	// 兜底（见 SystemRepo.Delete），约束为数据库层第二道防线。
	Currencies     []Currency        `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"currencies"`
	ExchangeRates  []ExchangeRate    `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"exchange_rates"`
	Products       []Product         `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"products"`
	Services       []ServiceItem     `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"services"`
	Wages          []Wage            `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"wages"`
	RealEstate     []RealEstate      `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"real_estate"`
	EconomicEvents []EconomicEvent   `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"economic_events"`
	BlackMarket    []BlackMarketItem `gorm:"foreignKey:SystemID;references:ID;constraint:OnDelete:CASCADE" json:"black_market"`
}

// Currency 单个货币单位定义
type Currency struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	SystemID   uint   `gorm:"index;not null" json:"system_id"`
	Name       string `gorm:"size:40;not null" json:"name"`
	Symbol     string `gorm:"size:8" json:"symbol"`
	Material   string `gorm:"size:20" json:"material"`
	FaceValue  int    `gorm:"not null" json:"face_value"`
	Diameter   string `gorm:"size:20" json:"diameter"`
	Obverse    string `gorm:"size:60" json:"obverse"`
	Reverse    string `gorm:"size:60" json:"reverse"`
	Edge       string `gorm:"size:60" json:"edge"`
	AcceptedIn string `gorm:"size:120" json:"accepted_in"`
	Sort       int    `gorm:"not null" json:"sort"`
}

// ExchangeRate 货币间兑换关系
type ExchangeRate struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	SystemID uint   `gorm:"index;not null" json:"system_id"`
	FromUnit string `gorm:"size:40;not null" json:"from_unit"`
	ToUnit   string `gorm:"size:40;not null" json:"to_unit"`
	Rate     string `gorm:"size:40;not null" json:"rate"`
	Note     string `gorm:"size:120" json:"note"`
}

// Product 商品价格记录
type Product struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	SystemID uint   `gorm:"index;not null" json:"system_id"`
	Category string `gorm:"size:40;not null" json:"category"`
	Name     string `gorm:"size:80;not null" json:"name"`
	Price    int    `gorm:"not null" json:"price"`
	Unit     string `gorm:"size:20" json:"unit"`
	Region   string `gorm:"size:40" json:"region"`
	Quality  string `gorm:"size:40" json:"quality"`
	Note     string `gorm:"size:120" json:"note"`
}

// ServiceItem 服务价格记录
type ServiceItem struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	SystemID uint   `gorm:"index;not null" json:"system_id"`
	Category string `gorm:"size:40;not null" json:"category"`
	Name     string `gorm:"size:80;not null" json:"name"`
	Price    int    `gorm:"not null" json:"price"`
	Unit     string `gorm:"size:20" json:"unit"`
	Region   string `gorm:"size:40" json:"region"`
	Note     string `gorm:"size:120" json:"note"`
}

// Wage 工资水平记录
type Wage struct {
	ID         uint   `gorm:"primaryKey" json:"id"`
	SystemID   uint   `gorm:"index;not null" json:"system_id"`
	Occupation string `gorm:"size:60;not null" json:"occupation"`
	Monthly    int    `gorm:"not null" json:"monthly"`
	Includes   string `gorm:"size:60" json:"includes"`
	Note       string `gorm:"size:120" json:"note"`
}

// RealEstate 土地与房产价格记录
type RealEstate struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	SystemID uint   `gorm:"index;not null" json:"system_id"`
	Type     string `gorm:"size:40;not null" json:"type"`
	Location string `gorm:"size:40;not null" json:"location"`
	Price    int    `gorm:"not null" json:"price"`
	Area     string `gorm:"size:40" json:"area"`
	Note     string `gorm:"size:120" json:"note"`
}

// EconomicEvent 经济情景事件
type EconomicEvent struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	SystemID  uint   `gorm:"index;not null" json:"system_id"`
	Type      string `gorm:"size:40;not null" json:"type"`
	Name      string `gorm:"size:80;not null" json:"name"`
	Cause     string `gorm:"size:200" json:"cause"`
	Magnitude string `gorm:"size:20" json:"magnitude"`
	Duration  string `gorm:"size:40" json:"duration"`
	Impact    string `gorm:"type:text" json:"impact"`
}

// BlackMarketItem 黑市商品价格记录
type BlackMarketItem struct {
	ID        uint   `gorm:"primaryKey" json:"id"`
	SystemID  uint   `gorm:"index;not null" json:"system_id"`
	Category  string `gorm:"size:40;not null" json:"category"`
	Name      string `gorm:"size:80;not null" json:"name"`
	Price     int    `gorm:"not null" json:"price"`
	RiskLevel string `gorm:"size:20" json:"risk_level"`
	Note      string `gorm:"size:120" json:"note"`
}
