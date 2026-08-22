package handler_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	"currency-generator/internal/handler"
	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// GET /api/v1/systems/:id -> Auth middleware identity -> SystemHandler.Get -> CurrencyService.Get.
func newSystemAccessFixture(t *testing.T) (*gin.Engine, *gorm.DB, uint, uint) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "system-access.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(
		&model.User{}, &model.CurrencySystem{}, &model.Currency{}, &model.ExchangeRate{},
		&model.Product{}, &model.ServiceItem{}, &model.Wage{}, &model.RealEstate{},
		&model.EconomicEvent{}, &model.BlackMarketItem{},
	); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	ownerA := model.User{Username: "owner-a", Email: "a@example.com", PasswordHash: "hash", Role: "user"}
	ownerB := model.User{Username: "owner-b", Email: "b@example.com", PasswordHash: "hash", Role: "user"}
	if err := db.Create(&ownerA).Error; err != nil {
		t.Fatalf("create owner A: %v", err)
	}
	if err := db.Create(&ownerB).Error; err != nil {
		t.Fatalf("create owner B: %v", err)
	}
	system := model.CurrencySystem{
		UserID: ownerA.ID, Name: "A system", Civilization: "medieval_fantasy",
		BaseUnit: "铜币", Radix: 10,
	}
	if err := db.Create(&system).Error; err != nil {
		t.Fatalf("create system: %v", err)
	}
	svc := service.NewCurrencyService(repository.NewSystemRepo(db), service.NewGenerator(7))
	engine := gin.New()
	engine.GET("/api/v1/systems/:id", func(c *gin.Context) {
		c.Set("ownerID", ownerB.ID)
		c.Set("userID", ownerB.ID)
		handler.NewSystemHandler(svc).Get(c)
	})
	return engine, db, ownerA.ID, system.ID
}

func TestCrossAccountSystemDetailsAreHidden(t *testing.T) {
	engine, _, _, systemID := newSystemAccessFixture(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/systems/"+itoa(systemID), nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code == http.StatusOK {
		t.Fatalf("cross-account system detail leaked through ownership boundary")
	}
	if rec.Code != http.StatusNotFound {
		t.Fatalf("cross-account system detail returned unexpected status: %d", rec.Code)
	}
}

func TestSystemDetailLookupRegression(t *testing.T) {
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "system-access-regression.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(
		&model.CurrencySystem{}, &model.Currency{}, &model.ExchangeRate{}, &model.Product{},
		&model.ServiceItem{}, &model.Wage{}, &model.RealEstate{}, &model.EconomicEvent{},
		&model.BlackMarketItem{},
	); err != nil {
		t.Fatalf("migrate systems: %v", err)
	}
	system := model.CurrencySystem{UserID: 9, Name: "owned", Civilization: "medieval_fantasy", BaseUnit: "铜币", Radix: 10}
	if err := db.Create(&system).Error; err != nil {
		t.Fatalf("create system: %v", err)
	}
	svc := service.NewCurrencyService(repository.NewSystemRepo(db), service.NewGenerator(11))
	got, err := svc.Get(system.UserID, system.ID)
	if err != nil || got.ID != system.ID {
		t.Fatalf("owner system lookup failed: got=%+v err=%v", got, err)
	}
}

func itoa(v uint) string {
	if v == 0 {
		return "0"
	}
	buf := [20]byte{}
	i := len(buf)
	for v > 0 {
		i--
		buf[i] = byte('0' + v%10)
		v /= 10
	}
	return string(buf[i:])
}
