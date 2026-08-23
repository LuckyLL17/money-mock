package api

import (
	"net/http"

	"currency-generator/config"
	"currency-generator/internal/handler"
	"currency-generator/internal/middleware"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// RouterDeps 路由依赖集合，由 main 装配后注入
type RouterDeps struct {
	Cfg        *config.Config
	AuthSvc    *service.AuthService
	CurrencySvc *service.CurrencyService
	ExportSvc  *service.ExportService
}

// NewRouter 装配 Gin 引擎与全部路由
func NewRouter(d *RouterDeps) *gin.Engine {
	if d.Cfg.App.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	r := gin.New()
	r.Use(middleware.Recovery())
	r.Use(middleware.CORS())
	r.Use(gin.Logger())

	authH := handler.NewAuthHandler(d.AuthSvc)
	sysH := handler.NewSystemHandler(d.CurrencySvc)
	expH := handler.NewExportHandler(d.CurrencySvc, d.ExportSvc)

	// 健康检查
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	v1 := r.Group("/api/v1")
	{
		// 认证路由（公开）
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authH.Register)
			auth.POST("/login", authH.Login)
		}
		// 需鉴权的认证路由
		authAuthed := v1.Group("/auth", middleware.Auth(d.AuthSvc))
		{
			authAuthed.GET("/profile", authH.Profile)
		}

		// 文明风格列表（公开）
		v1.GET("/systems/civilizations", sysH.Civilizations)

		// 体系路由（多数需鉴权）
		systems := v1.Group("/systems")
		systems.Use(middleware.Auth(d.AuthSvc))
		{
			systems.POST("/generate", sysH.Generate)
			systems.GET("", sysH.List)
			systems.GET("/:id", sysH.Get)
			systems.PUT("/:id", sysH.Update)
			systems.DELETE("/:id", sysH.Delete)
			systems.POST("/:id/regenerate", sysH.Regenerate)
			systems.PUT("/:id/lock", sysH.LockFields)
			systems.GET("/:id/export", expH.Export)
			systems.GET("/:id/preview", expH.PreviewTable)
			systems.GET("/:id/html", expH.PreviewHTML)
		}
	}

	// 静态前端资源
	r.Static("/web", "./web")
	r.GET("/", func(c *gin.Context) {
		c.Redirect(http.StatusFound, "/web/")
	})
	return r
}
