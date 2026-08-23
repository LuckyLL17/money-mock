package main

import (
	"fmt"
	"log"

	"currency-generator/api"
	"currency-generator/config"
	"currency-generator/internal/bootstrap"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"go.uber.org/zap"
)

func main() {
	cfg, err := config.Load("config/config.yaml")
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}
	logger, err := bootstrap.InitLogger(cfg)
	if err != nil {
		log.Fatalf("初始化日志失败: %v", err)
	}
	defer func() { _ = logger.Sync() }()

	db, err := bootstrap.InitDB(cfg)
	if err != nil {
		logger.Fatal("初始化数据库失败", zap.Error(err))
	}
	logger.Info("数据库连接成功", zap.String("driver", cfg.Database.Driver))

	userRepo := repository.NewUserRepo(db)
	sysRepo := repository.NewSystemRepo(db)
	generator := service.NewGenerator(cfg.Generator.RandomSeed)
	authSvc := service.NewAuthService(userRepo, cfg.App.JWTSecret, cfg.App.JWTExpire)
	currencySvc := service.NewCurrencyService(sysRepo, generator)
	exportSvc := service.NewExportService()

	deps := &api.RouterDeps{
		Cfg:         cfg,
		AuthSvc:     authSvc,
		CurrencySvc: currencySvc,
		ExportSvc:   exportSvc,
	}
	engine := api.NewRouter(deps)

	addr := fmt.Sprintf(":%d", cfg.App.Port)
	logger.Info("服务启动", zap.String("addr", addr), zap.String("env", cfg.App.Env))
	if err := engine.Run(addr); err != nil {
		logger.Fatal("服务退出", zap.Error(err))
	}
}
