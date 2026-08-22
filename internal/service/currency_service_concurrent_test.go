package service_test

import (
	"path/filepath"
	"sync"
	"testing"

	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// newTestDB 构造一个临时 SQLite 库并完成迁移，供服务层并发测试使用。
// 使用 file: 之外的纯内存会话在每个连接上隔离，故采用共享内存 DSN 保证连接池一致。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	dsn := filepath.Join(t.TempDir(), "concurrency_test.db")
	db, err := gorm.Open(sqlite.Open(dsn), &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
	})
	if err != nil {
		t.Fatalf("打开测试数据库失败: %v", err)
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
		t.Fatalf("自动迁移失败: %v", err)
	}
	return db
}

// TestCurrencyServiceGenerateConcurrent 验证并发生成体系时：
//   - 无数据竞争（配合 -race 运行）；
//   - 批次标识互不覆盖，每条体系携带唯一 generation_id；
//   - 生成结果可用（含货币、商品与描述）。
//
// 覆盖真实生成入口链路：业务服务 CurrencyService -> 生成器 Generator -> 仓储 SystemRepo。
func TestCurrencyServiceGenerateConcurrent(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewSystemRepo(db)
	gen := service.NewGenerator(0)
	svc := service.NewCurrencyService(repo, gen)

	const n = 32
	var wg sync.WaitGroup
	wg.Add(n)

	type result struct {
		id    uint64
		name  string
		desc  string
		currs int
		prods int
	}
	results := make(chan result, n)
	errs := make(chan error, n)

	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			req := &model.SystemGenerateRequest{
				Civilization:  "medieval_fantasy",
				CurrencyCount: 5,
				Radix:         10,
				Name:          "并发体系",
			}
			sys, err := svc.Generate(uint(i+1), req)
			if err != nil {
				errs <- err
				return
			}
			results <- result{
				id:    sys.GenerationID,
				name:  sys.Name,
				desc:  sys.Description,
				currs: len(sys.Currencies),
				prods: len(sys.Products),
			}
		}(i)
	}

	wg.Wait()
	close(results)
	close(errs)

	for err := range errs {
		t.Fatalf("并发生成失败: %v", err)
	}

	// 批次标识必须互不覆盖：全部唯一且非零
	seen := map[uint64]bool{}
	count := 0
	for r := range results {
		count++
		if r.id == 0 {
			t.Fatalf("批次标识为零值")
		}
		if seen[r.id] {
			t.Fatalf("批次标识重复: %d", r.id)
		}
		seen[r.id] = true
		// 结果可用性校验
		if r.currs == 0 || r.prods == 0 || r.desc == "" {
			t.Fatalf("生成结果不可用: currs=%d prods=%d desc=%q", r.currs, r.prods, r.desc)
		}
	}
	if count != n {
		t.Fatalf("结果数量不符: got %d want %d", count, n)
	}
}

// TestCurrencyServiceRegenerateConcurrent 验证并发局部重生成无竞争、结果可用。
func TestCurrencyServiceRegenerateConcurrent(t *testing.T) {
	db := newTestDB(t)
	repo := repository.NewSystemRepo(db)
	gen := service.NewGenerator(0)
	svc := service.NewCurrencyService(repo, gen)

	// 先生成一个体系供局部重生成使用
	sys, err := svc.Generate(1, &model.SystemGenerateRequest{
		Civilization:  "medieval_fantasy",
		CurrencyCount: 5,
		Radix:         10,
	})
	if err != nil {
		t.Fatalf("预生成体系失败: %v", err)
	}

	const n = 16
	var wg sync.WaitGroup
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func() {
			defer wg.Done()
			_, err := svc.Regenerate(1, sys.ID, &model.RegenerateRequest{
				Sections: []string{"products"},
			})
			if err != nil {
				t.Errorf("并发重生成失败: %v", err)
			}
		}()
	}
	wg.Wait()

	// 最终结果应仍可用：商品非空
	got, err := svc.Get(1, sys.ID)
	if err != nil {
		t.Fatalf("查询体系失败: %v", err)
	}
	if len(got.Products) == 0 {
		t.Fatalf("重生成后商品为空")
	}
}
