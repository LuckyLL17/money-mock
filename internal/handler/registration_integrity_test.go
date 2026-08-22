package handler_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"currency-generator/api"
	"currency-generator/internal/handler"
	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// POST /api/v1/auth/register -> AuthService.Register -> UserRepo.Create.
func newRegistrationEngine(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "registration.db")+"?_busy_timeout=10000"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("migrate users: %v", err)
	}
	authSvc := service.NewAuthService(repository.NewUserRepo(db), "registration-secret", 72)
	engine := gin.New()
	authHandler := handler.NewAuthHandler(authSvc)
	engine.POST("/api/v1/auth/register", authHandler.Register)
	return engine, db
}

func TestConcurrentRegistrationIntegrity(t *testing.T) {
	engine, db := newRegistrationEngine(t)
	const requests = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	responses := make(chan int, requests)
	for i := 0; i < requests; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register",
				strings.NewReader(`{"username":"same-user","email":"same@example.com","password":"password123"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			responses <- rec.Code
		}()
	}
	close(start)
	wg.Wait()
	close(responses)

	var users []model.User
	if err := db.Find(&users).Error; err != nil {
		t.Fatalf("load users: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("duplicate account persisted: got %d users after concurrent registration", len(users))
	}
	if users[0].Role != "admin" {
		t.Fatalf("first concurrent registration lost administrator role: %q", users[0].Role)
	}
	conflicts := 0
	for code := range responses {
		if code == http.StatusConflict {
			conflicts++
		}
	}
	if conflicts != requests-1 {
		t.Fatalf("concurrent duplicate registration returned %d conflicts, want %d", conflicts, requests-1)
	}
}

func TestSequentialRegistrationRegression(t *testing.T) {
	engine, db := newRegistrationEngine(t)
	for i := 0; i < 2; i++ {
		body := fmt.Sprintf(`{"username":"user-%d","email":"user-%d@example.com","password":"password123"}`, i, i)
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		engine.ServeHTTP(rec, req)
		if rec.Code != http.StatusCreated {
			t.Fatalf("sequential registration failed: status=%d body=%s", rec.Code, rec.Body.String())
		}
	}
	var users []model.User
	if err := db.Find(&users).Error; err != nil {
		t.Fatalf("load users: %v", err)
	}
	if len(users) != 2 || users[0].Role != "admin" {
		t.Fatalf("sequential registration state is invalid: %+v", users)
	}
}

var _ = api.RouterDeps{}
