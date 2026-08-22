package handler_test

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"currency-generator/internal/handler"
	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// GET /api/v1/systems/:id/html -> ExportHandler.PreviewHTML -> ExportService.Export.
func newExportFixture(t *testing.T) (*gin.Engine, uint) {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(filepath.Join(t.TempDir(), "export.db")), &gorm.Config{})
	if err != nil {
		t.Fatalf("open database: %v", err)
	}
	if err := db.AutoMigrate(
		&model.CurrencySystem{}, &model.Currency{}, &model.ExchangeRate{}, &model.Product{},
		&model.ServiceItem{}, &model.Wage{}, &model.RealEstate{}, &model.EconomicEvent{}, &model.BlackMarketItem{},
	); err != nil {
		t.Fatalf("migrate database: %v", err)
	}
	system := model.CurrencySystem{
		UserID: 4, Name: "<system-name>", Civilization: "medieval_fantasy", BaseUnit: "铜币", Radix: 10,
		Description: "<description>",
	}
	if err := db.Create(&system).Error; err != nil {
		t.Fatalf("create system: %v", err)
	}
	svc := service.NewCurrencyService(repository.NewSystemRepo(db), service.NewGenerator(31))
	exp := handler.NewExportHandler(svc, service.NewExportService())
	engine := gin.New()
	engine.GET("/api/v1/systems/:id/html", func(c *gin.Context) {
		c.Set("userID", uint(4))
		exp.PreviewHTML(c)
	})
	return engine, system.ID
}

func TestHTMLExportEscapesRuntimeContent(t *testing.T) {
	engine, systemID := newExportFixture(t)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/systems/"+itoa(systemID)+"/html?header="+
		"%3Cscript%3Eheader%3C%2Fscript%3E&footer=%3Cimg%20src%3Dx%20onerror%3Dalert(1)%3E&title=%3Cb%3Etitle%3C%2Fb%3E", nil)
	rec := httptest.NewRecorder()
	engine.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("HTML export failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	if strings.Contains(body, "<script>header</script>") ||
		strings.Contains(body, "<img src=x onerror=alert(1)>") ||
		strings.Contains(body, "<b>title</b>") ||
		strings.Contains(body, "<system-name>") ||
		strings.Contains(body, "<description>") {
		t.Fatalf("HTML export emitted unescaped runtime markup: %s", body)
	}
	if !strings.Contains(body, "&lt;script&gt;") || !strings.Contains(body, "&lt;system-name&gt;") {
		t.Fatalf("HTML export did not preserve runtime values as text: %s", body)
	}
}

func TestTextExportRegression(t *testing.T) {
	svc := service.NewExportService()
	_, content, err := svc.Export(&model.CurrencySystem{Name: "plain", Civilization: "modern"}, model.ExportTable)
	if err != nil || !strings.Contains(content, "plain") {
		t.Fatalf("text export regression failed: err=%v content=%s", err, content)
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
