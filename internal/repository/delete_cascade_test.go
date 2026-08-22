package repository_test

import (
	"path/filepath"
	"testing"

	"currency-generator/config"
	"currency-generator/internal/bootstrap"
	"currency-generator/internal/model"
	"currency-generator/internal/repository"

	"gorm.io/gorm"
)

// DELETE /api/v1/systems/:id -> CurrencyService.Delete -> SystemRepo.Delete.
func newDeleteFixture(t *testing.T) (*gorm.DB, uint) {
	t.Helper()
	db, err := bootstrap.InitDB(&config.Config{
		App:      config.AppConfig{Port: 8080, JWTSecret: "delete-secret"},
		Database: config.DBConfig{Driver: "sqlite", SQLitePath: filepath.Join(t.TempDir(), "delete.db")},
	})
	if err != nil {
		t.Fatalf("init database: %v", err)
	}
	system := model.CurrencySystem{
		UserID: 1, Name: "delete-me", Civilization: "medieval_fantasy", BaseUnit: "铜币", Radix: 10,
		Currencies: []model.Currency{{Name: "child-marker", FaceValue: 1, Sort: 0}},
		Products:   []model.Product{{Category: "test", Name: "product-marker", Price: 1}},
	}
	if err := db.Create(&system).Error; err != nil {
		t.Fatalf("create system: %v", err)
	}
	return db, system.ID
}

func TestDeleteRemovesAllRelatedRecords(t *testing.T) {
	db, systemID := newDeleteFixture(t)
	if err := repository.NewSystemRepo(db).Delete(systemID); err != nil {
		t.Fatalf("delete system: %v", err)
	}
	var currencies int64
	var products int64
	if err := db.Model(&model.Currency{}).Where("system_id = ?", systemID).Count(&currencies).Error; err != nil {
		t.Fatalf("count currencies: %v", err)
	}
	if err := db.Model(&model.Product{}).Where("system_id = ?", systemID).Count(&products).Error; err != nil {
		t.Fatalf("count products: %v", err)
	}
	if currencies != 0 || products != 0 {
		t.Fatalf("orphaned related records remain: currencies=%d products=%d", currencies, products)
	}
}

func TestDeleteRegressionLeavesNoParent(t *testing.T) {
	db, systemID := newDeleteFixture(t)
	if err := repository.NewSystemRepo(db).Delete(systemID); err != nil {
		t.Fatalf("delete system: %v", err)
	}
	var count int64
	if err := db.Unscoped().Model(&model.CurrencySystem{}).Where("id = ?", systemID).Count(&count).Error; err != nil {
		t.Fatalf("count deleted system: %v", err)
	}
	if count != 0 {
		t.Fatalf("deleted system still exists: %d", count)
	}
}
