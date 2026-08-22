package handler_test

// Coverage markers: POST /api/v1/systems/generate, SystemHandler.Generate, CurrencyService.Generate, SystemRepo.Create.

import (
	"bytes"
	"context"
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

func TestCancelledGenerationDoesNotPersist(t *testing.T) {
	router, db := newCancelledGenerationRouter(t)
	token := registerCancelledGenerationUser(t, router)

	req := httptest.NewRequest(http.MethodPost, "/api/v1/systems/generate", bytes.NewBufferString(`{"civilization":"medieval_fantasy","name":"cancelled","currency_count":3}`))
	req.Header.Set("Authorization", "Bearer "+token)
	ctx, cancel := context.WithCancel(req.Context())
	cancel()
	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	var count int64
	if err := db.Model(&model.CurrencySystem{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("cancelled generation persisted %d systems", count)
	}
	if rec.Code == http.StatusCreated {
		t.Fatalf("cancelled generation unexpectedly returned success: %s", rec.Body.String())
	}
}

func TestGenerationAfterCancellationRegression(t *testing.T) {
	router, db := newCancelledGenerationRouter(t)
	token := registerCancelledGenerationUser(t, router)
	rec := performCancelledGenerationRequest(t, router, token, `{"civilization":"medieval_fantasy","name":"normal","currency_count":3}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("normal generation failed with status %d: %s", rec.Code, rec.Body.String())
	}

	var count int64
	if err := db.Model(&model.CurrencySystem{}).Count(&count).Error; err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("normal generation persisted %d systems, want 1", count)
	}
}

func newCancelledGenerationRouter(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:money007_%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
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
	authSvc := service.NewAuthService(userRepo, "test-secret", 1)
	currencySvc := service.NewCurrencyService(systemRepo, service.NewGenerator(7))
	return api.NewRouter(&api.RouterDeps{
		Cfg:         &config.Config{App: config.AppConfig{Env: "test"}},
		AuthSvc:     authSvc,
		CurrencySvc: currencySvc,
		ExportSvc:   service.NewExportService(),
	}), db
}

func registerCancelledGenerationUser(t *testing.T, router *gin.Engine) string {
	t.Helper()
	rec := performCancelledGenerationRequest(t, router, "", `{"username":"cancel-user","email":"cancel@example.com","password":"password123"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("registration failed with status %d: %s", rec.Code, rec.Body.String())
	}
	var resp model.AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Token == "" {
		t.Fatal("registration returned an empty token")
	}
	return resp.Token
}

func performCancelledGenerationRequest(t *testing.T, router *gin.Engine, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	path := "/api/v1/auth/register"
	if token != "" {
		path = "/api/v1/systems/generate"
	}
	req := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
