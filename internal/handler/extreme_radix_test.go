package handler_test

// Coverage markers: POST /api/v1/systems/generate, SystemHandler.Generate, CurrencyService.Generate, Generator.Generate.

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"currency-generator/api"
	"currency-generator/config"
	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func TestExtremeRadixDoesNotProduceInvalidValues(t *testing.T) {
	router, db := newExtremeRadixRouter(t)
	token := registerExtremeRadixUser(t, router)
	rec := extremeRadixRequest(t, router, token, `{"civilization":"medieval_fantasy","name":"extreme","radix":2000000000,"currency_count":6}`)
	switch rec.Code {
	case http.StatusBadRequest:
		var count int64
		if err := db.Model(&model.CurrencySystem{}).Count(&count).Error; err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("rejected extreme radix persisted %d systems", count)
		}
	case http.StatusCreated:
		var system model.CurrencySystem
		if err := json.Unmarshal(rec.Body.Bytes(), &system); err != nil {
			t.Fatal(err)
		}
		if system.Radix > 1000 {
			t.Fatalf("extreme radix was not bounded: got %d", system.Radix)
		}
		for _, currency := range system.Currencies {
			if currency.FaceValue <= 0 {
				t.Fatalf("extreme radix returned invalid face value %d", currency.FaceValue)
			}
		}
	default:
		t.Fatalf("extreme radix returned unexpected status %d", rec.Code)
	}
}

func TestNormalRadixGenerationRegression(t *testing.T) {
	router, _ := newExtremeRadixRouter(t)
	token := registerExtremeRadixUser(t, router)
	rec := extremeRadixRequest(t, router, token, `{"civilization":"medieval_fantasy","name":"normal","radix":10,"currency_count":4}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("normal radix generation failed with status %d: %s", rec.Code, rec.Body.String())
	}
	var system model.CurrencySystem
	if err := json.Unmarshal(rec.Body.Bytes(), &system); err != nil {
		t.Fatal(err)
	}
	for _, currency := range system.Currencies {
		if currency.FaceValue <= 0 {
			t.Fatalf("normal radix returned invalid face value %d", currency.FaceValue)
		}
	}
}

func newExtremeRadixRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:money010_%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
	if err != nil {
		t.Fatal(err)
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
		t.Fatal(err)
	}
	userRepo := repository.NewUserRepo(db)
	systemRepo := repository.NewSystemRepo(db)
	return api.NewRouter(&api.RouterDeps{
		Cfg:         &config.Config{App: config.AppConfig{Env: "test"}},
		AuthSvc:     service.NewAuthService(userRepo, "test-secret", 1),
		CurrencySvc: service.NewCurrencyService(systemRepo, service.NewGenerator(10)),
		ExportSvc:   service.NewExportService(),
	}), db
}

func registerExtremeRadixUser(t *testing.T, router *gin.Engine) string {
	t.Helper()
	rec := extremeRadixRequest(t, router, "", `{"username":"radix-user","email":"radix@example.com","password":"password123"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("registration failed with status %d: %s", rec.Code, rec.Body.String())
	}
	var resp model.AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp.Token
}

func extremeRadixRequest(t *testing.T, router *gin.Engine, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	path := "/api/v1/auth/register"
	if token != "" {
		path = "/api/v1/systems/generate"
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
