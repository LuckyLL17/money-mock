package repository

import (
	"regexp"
	"testing"

	"currency-generator/internal/model"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// newTestDB 构建内存 SQLite 库并执行迁移，启用外键以贴近生产契约。
func newTestDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open("file::memory:?_foreign_keys=on"), &gorm.Config{})
	if err != nil {
		t.Fatalf("打开内存库失败: %v", err)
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
		t.Fatalf("迁移失败: %v", err)
	}
	return db
}

// seedSystem 写入一条体系，所有子表至少一条记录，便于校验删除后是否残留。
func seedSystem(t *testing.T, db *gorm.DB, id uint) {
	t.Helper()
	s := &model.CurrencySystem{
		ID:           id, // 直接指定主键，便于复用同一 ID 验证残留
		UserID:       1,
		Name:         "测试体系",
		Civilization: "medieval_fantasy",
		BaseUnit:     "铜币",
		Radix:        10,
		Currencies: []model.Currency{{Name: "铜币", FaceValue: 1, Sort: 1}},
		ExchangeRates: []model.ExchangeRate{{FromUnit: "铜币", ToUnit: "银币", Rate: "1:10"}},
		Products: []model.Product{{Category: "粮食", Name: "面包", Price: 2}},
		Services: []model.ServiceItem{{Category: "住宿", Name: "客房", Price: 10}},
		Wages: []model.Wage{{Occupation: "学徒", Monthly: 120}},
		RealEstate: []model.RealEstate{{Type: "茅屋", Location: "乡村", Price: 50}},
		EconomicEvents: []model.EconomicEvent{{Type: "通胀", Name: "铜币贬值", Magnitude: "低"}},
		BlackMarket: []model.BlackMarketItem{{Category: "违禁", Name: "私盐", Price: 30}},
	}
	if err := db.Create(s).Error; err != nil {
		t.Fatalf("写入测试体系失败: %v", err)
	}
}

// childTables 是所有应随体系级联删除的子表，用于残留计数校验。
var childTables = []struct {
	name  string
	model interface{}
}{
	{"currencies", &model.Currency{}},
	{"exchange_rates", &model.ExchangeRate{}},
	{"products", &model.Product{}},
	{"service_items", &model.ServiceItem{}},
	{"wages", &model.Wage{}},
	{"real_estates", &model.RealEstate{}},
	{"economic_events", &model.EconomicEvent{}},
	{"black_market_items", &model.BlackMarketItem{}},
}

func countChildren(t *testing.T, db *gorm.DB, systemID uint) map[string]int64 {
	t.Helper()
	out := map[string]int64{}
	for _, ct := range childTables {
		var n int64
		if err := db.Model(ct.model).Where("system_id = ?", systemID).Count(&n).Error; err != nil {
			t.Fatalf("统计 %s 失败: %v", ct.name, err)
		}
		out[ct.name] = n
	}
	return out
}

// TestDeleteRemovesAllAssociatedRecords 验证删除体系后所有关联子表零残留。
// 这是该 bug 的回归测试：修复前 Delete 仅删除主表，子表作为孤立记录残留，
// 后续生成同 ID 体系时会被误读为新体系数据，污染查询结果。
func TestDeleteRemovesAllAssociatedRecords(t *testing.T) {
	db := newTestDB(t)
	repo := NewSystemRepo(db)

	seedSystem(t, db, 1)

	// 删除前：每张子表都应有 1 条记录
	if got := countChildren(t, db, 1); got["currencies"] != 1 || got["black_market_items"] != 1 {
		t.Fatalf("删除前子表应有数据, got %+v", got)
	}

	if err := repo.Delete(1); err != nil {
		t.Fatalf("删除体系失败: %v", err)
	}

	// 删除后：每张子表必须为 0，杜绝孤立残留
	for name, n := range countChildren(t, db, 1) {
		if n != 0 {
			t.Errorf("删除后 %s 仍有 %d 条残留记录", name, n)
		}
	}

	// 主表也应不存在
	var cnt int64
	db.Unscoped().Model(&model.CurrencySystem{}).Where("id = ?", 1).Count(&cnt)
	if cnt != 0 {
		t.Errorf("删除后主表仍残留 %d 条记录", cnt)
	}
}

// TestDeleteIsAtomic 验证删除为事务：模拟子表清理触发错误时主表不被单独删除，
// 避免出现"主表已删、子表残留"的半删除状态。
func TestDeleteIsAtomic(t *testing.T) {
	db := newTestDB(t)
	repo := NewSystemRepo(db)
	seedSystem(t, db, 1)

	// 注入一个会在删除 wages 表之后触发失败的钩子：用 AFTER DELETE 触发器
	// 在 economic_events 删除时抛错，模拟中途失败。
	if err := db.Exec(`CREATE TRIGGER boom_before_del_econ DELETE ON economic_events BEGIN SELECT RAISE(ABORT, 'injected failure'); END`).Error; err != nil {
		t.Fatalf("创建触发器失败: %v", err)
	}

	err := repo.Delete(1)
	if err == nil {
		t.Fatalf("期望事务因注入失败而回滚, 实际无错误")
	}
	if !regexp.MustCompile(`injected failure`).MatchString(err.Error()) {
		t.Fatalf("未传播注入错误, got %v", err)
	}

	// 事务回滚：主表与所有子表都应保持原状（仍有 1 条），证明未半删除
	var mainCnt int64
	db.Unscoped().Model(&model.CurrencySystem{}).Where("id = ?", 1).Count(&mainCnt)
	if mainCnt != 1 {
		t.Errorf("事务回滚后主表应保留, got %d", mainCnt)
	}
	for name, n := range countChildren(t, db, 1) {
		if n != 1 {
			t.Errorf("事务回滚后 %s 应保留 1 条, got %d", name, n)
		}
	}
}
