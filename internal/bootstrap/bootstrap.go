package bootstrap

import (
	"fmt"
	"os"
	"path/filepath"

	"currency-generator/config"
	"currency-generator/internal/model"

	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// InitLogger 初始化 Zap 日志器，按配置决定级别、编码与输出路径
func InitLogger(cfg *config.Config) (*zap.Logger, error) {
	level := zapcore.InfoLevel
	_ = level.UnmarshalText([]byte(cfg.Log.Level))
	encoding := cfg.Log.Encoding
	if encoding == "" {
		encoding = "json"
	}
	zcfg := zap.NewProductionConfig()
	zcfg.Level = zap.NewAtomicLevelAt(level)
	zcfg.Encoding = encoding
	zcfg.EncoderConfig.EncodeTime = zapcore.ISO8601TimeEncoder
	if cfg.Log.Output != "" {
		if dir := filepath.Dir(cfg.Log.Output); dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, err
			}
		}
		zcfg.OutputPaths = []string{cfg.Log.Output, "stdout"}
	}
	return zcfg.Build()
}

// InitDB 初始化数据库连接并执行模型自动迁移。
//
// 生命周期契约：外键在连接层启用（_foreign_keys=on），配合模型声明的
// constraint:OnDelete:CASCADE，AutoMigrate 将把级联约束落库为 ON DELETE CASCADE，
// 作为删除体系的数据库层防线。应用层 SystemRepo.Delete 仍显式级联删除子表，
// 二者共同保证删除后无关联残留，而非仅在查询层过滤。原 _foreign_keys=off 会
// 使任何外键约束形同虚设，是导致删除主表后子表残留的根因之一。
func InitDB(cfg *config.Config) (*gorm.DB, error) {
	var dialector gorm.Dialector
	switch cfg.Database.Driver {
	case "sqlite":
		dialector = sqlite.Open(cfg.Database.SQLitePath + "?_foreign_keys=on")
	default:
		return nil, fmt.Errorf("不支持的驱动: %s", cfg.Database.Driver)
	}
	db, err := gorm.Open(dialector, &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Warn),
	})
	if err != nil {
		return nil, err
	}
	if err := db.AutoMigrate(
		&model.User{},
		&model.CurrencySystem{},
		&model.Currency{},
		&model.ExchangeRate{},
		&model.Product{},
		&model.ServiceItem{},
		&model.Wage{},
		&model.RealEstate{},
		&model.EconomicEvent{},
		&model.BlackMarketItem{},
	); err != nil {
		return nil, fmt.Errorf("自动迁移失败: %w", err)
	}
	return db, nil
}
