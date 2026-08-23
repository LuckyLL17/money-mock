package handler_test

// Coverage markers: PUT /api/v1/systems/:id, SystemHandler.Update, CurrencyService.Update, SystemRepo.Update.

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

func TestPartialSystemUpdatePreservesExistingContent(t *testing.T) {
	router := newPartialUpdateRouter(t)
	token := registerPartialUpdateUser(t, router)
	systemID, originalDescription := createPartialUpdateSystem(t, router, token)

	rec := partialUpdateRequest(t, router, token, http.MethodPut, fmt.Sprintf("/api/v1/systems/%d", systemID), `{"name":"renamed"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("partial update failed with status %d: %s", rec.Code, rec.Body.String())
	}
	detail := getPartialUpdateSystem(t, router, token, systemID)
	if detail.Name != "renamed" {
		t.Fatalf("updated name = %q, want renamed", detail.Name)
	}
	if detail.Description != originalDescription {
		t.Fatalf("partial update cleared description: got %q, want %q", detail.Description, originalDescription)
	}
}

func TestCompleteSystemUpdateRegression(t *testing.T) {
	router := newPartialUpdateRouter(t)
	token := registerPartialUpdateUser(t, router)
	systemID, _ := createPartialUpdateSystem(t, router, token)

	rec := partialUpdateRequest(t, router, token, http.MethodPut, fmt.Sprintf("/api/v1/systems/%d", systemID), `{"name":"renamed","description":"updated description"}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("complete update failed with status %d: %s", rec.Code, rec.Body.String())
	}
	detail := getPartialUpdateSystem(t, router, token, systemID)
	if detail.Name != "renamed" || detail.Description != "updated description" {
		t.Fatalf("complete update returned name=%q description=%q", detail.Name, detail.Description)
	}
}

func newPartialUpdateRouter(t *testing.T) *gin.Engine {
	t.Helper()
	gin.SetMode(gin.TestMode)
	db, err := gorm.Open(sqlite.Open(fmt.Sprintf("file:money009_%s?mode=memory&cache=shared", t.Name())), &gorm.Config{})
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
		CurrencySvc: service.NewCurrencyService(systemRepo, service.NewGenerator(9)),
		ExportSvc:   service.NewExportService(),
	})
}

func registerPartialUpdateUser(t *testing.T, router *gin.Engine) string {
	t.Helper()
	rec := partialUpdateRequest(t, router, "", http.MethodPost, "/api/v1/auth/register", `{"username":"edit-user","email":"edit@example.com","password":"password123"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("registration failed with status %d: %s", rec.Code, rec.Body.String())
	}
	var resp model.AuthResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	return resp.Token
}

func createPartialUpdateSystem(t *testing.T, router *gin.Engine, token string) (uint, string) {
	t.Helper()
	rec := partialUpdateRequest(t, router, token, http.MethodPost, "/api/v1/systems/generate", `{"civilization":"steampunk","name":"original","currency_count":3}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("generation failed with status %d: %s", rec.Code, rec.Body.String())
	}
	var system model.CurrencySystem
	if err := json.Unmarshal(rec.Body.Bytes(), &system); err != nil {
		t.Fatal(err)
	}
	return system.ID, system.Description
}

func getPartialUpdateSystem(t *testing.T, router *gin.Engine, token string, id uint) model.CurrencySystem {
	t.Helper()
	rec := partialUpdateRequest(t, router, token, http.MethodGet, fmt.Sprintf("/api/v1/systems/%d", id), "")
	if rec.Code != http.StatusOK {
		t.Fatalf("detail lookup failed with status %d: %s", rec.Code, rec.Body.String())
	}
	var system model.CurrencySystem
	if err := json.Unmarshal(rec.Body.Bytes(), &system); err != nil {
		t.Fatal(err)
	}
	return system
}

func partialUpdateRequest(t *testing.T, router *gin.Engine, token string, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
