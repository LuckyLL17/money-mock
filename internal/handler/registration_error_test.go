package handler_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"currency-generator/internal/handler"
	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// POST /api/v1/auth/register -> AuthService.Register -> UserRepo.Create must preserve
// the repository error identity for the HTTP handler.
func newRegistrationErrorEngine(t *testing.T) (*gin.Engine, *gorm.DB) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "registration-error.db")+"?_busy_timeout=10000"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(&model.User{}); err != nil {
		t.Fatalf("migrate users: %v", err)
	}
	if err := db.Exec("CREATE UNIQUE INDEX users_username_unique ON users(username)").Error; err != nil {
		t.Fatalf("create unique index: %v", err)
	}
	authSvc := service.NewAuthService(repository.NewUserRepo(db), "registration-error-secret", 72)
	engine := gin.New()
	engine.POST("/api/v1/auth/register", handler.NewAuthHandler(authSvc).Register)
	return engine, db
}

func TestRegistrationDatabaseConflictIsHTTPConflict(t *testing.T) {
	engine, _ := newRegistrationErrorEngine(t)
	start := make(chan struct{})
	var wg sync.WaitGroup
	responses := make(chan int, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register",
				strings.NewReader(`{"username":"conflict-user","email":"conflict@example.com","password":"password123"}`))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			engine.ServeHTTP(rec, req)
			responses <- rec.Code
		}()
	}
	close(start)
	wg.Wait()
	close(responses)
	created, conflicts, servers := 0, 0, 0
	for code := range responses {
		switch code {
		case http.StatusCreated:
			created++
		case http.StatusConflict:
			conflicts++
		case http.StatusInternalServerError:
			servers++
		}
	}
	if created != 1 || conflicts != 1 || servers != 0 {
		t.Fatalf("database conflict was misclassified: created=%d conflicts=%d servers=%d", created, conflicts, servers)
	}
}

func TestRegistrationNormalFlowRegression(t *testing.T) {
	engine, _ := newRegistrationErrorEngine(t)
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/register",
		strings.NewReader(`{"username":"normal-user","email":"normal@example.com","password":"password123"}`))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("normal registration failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
}
