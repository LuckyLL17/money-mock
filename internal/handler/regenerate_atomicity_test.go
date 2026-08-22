package handler_test

import (
	"path/filepath"
	"testing"

	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// POST /api/v1/systems/:id/regenerate -> CurrencyService.Regenerate -> SystemRepo.ReplaceSection.
func newRegenerationFixture(t *testing.T) (*service.CurrencyService, *gorm.DB, uint) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "regenerate.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(
		&model.CurrencySystem{}, &model.Currency{}, &model.ExchangeRate{}, &model.Product{},
		&model.ServiceItem{}, &model.Wage{}, &model.RealEstate{}, &model.EconomicEvent{},
		&model.BlackMarketItem{},
	); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	system := model.CurrencySystem{
		UserID: 1, Name: "stable", Civilization: "medieval_fantasy", BaseUnit: "铜币", Radix: 10,
		Currencies: []model.Currency{{Name: "original-marker", FaceValue: 1, Sort: 0}},
	}
	if err := db.Create(&system).Error; err != nil {
		t.Fatalf("create system: %v", err)
	}
	return service.NewCurrencyService(repository.NewSystemRepo(db), service.NewGenerator(17)), db, system.ID
}

func TestFailedMultiSectionRegenerationRollsBack(t *testing.T) {
	svc, db, systemID := newRegenerationFixture(t)
	_, err := svc.Regenerate(1, systemID, &model.RegenerateRequest{
		Sections: []string{"currencies", "unsupported-section"},
	})
	if err == nil {
		t.Fatalf("invalid later section unexpectedly succeeded")
	}
	var currencies []model.Currency
	if err := db.Where("system_id = ?", systemID).Find(&currencies).Error; err != nil {
		t.Fatalf("reload currencies: %v", err)
	}
	if len(currencies) != 1 || currencies[0].Name != "original-marker" {
		t.Fatalf("partial regeneration committed before failure: %+v", currencies)
	}
}

func TestSingleSectionRegenerationRegression(t *testing.T) {
	svc, db, systemID := newRegenerationFixture(t)
	if _, err := svc.Regenerate(1, systemID, &model.RegenerateRequest{Sections: []string{"currencies"}}); err != nil {
		t.Fatalf("valid regeneration failed: %v", err)
	}
	var currencies []model.Currency
	if err := db.Where("system_id = ?", systemID).Find(&currencies).Error; err != nil {
		t.Fatalf("reload currencies: %v", err)
	}
	if len(currencies) == 0 || currencies[0].Name == "original-marker" {
		t.Fatalf("valid regeneration did not replace the section: %+v", currencies)
	}
}
