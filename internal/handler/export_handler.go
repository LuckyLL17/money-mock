package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// ExportHandler 导出 HTTP 处理器，对接导出物价表与货币兑换表路由
type ExportHandler struct {
	sysSvc *service.CurrencyService
	expSvc *service.ExportService
}

// NewExportHandler 构造导出处理器实例
func NewExportHandler(sys *service.CurrencyService, exp *service.ExportService) *ExportHandler {
	return &ExportHandler{sysSvc: sys, expSvc: exp}
}

// Export 根据格式参数导出体系
// GET /api/v1/systems/:id/export?format=table|json|pdf
func (h *ExportHandler) Export(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	formatParam := strings.ToLower(c.DefaultQuery("format", "table"))
	format, err := parseFormat(formatParam)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	system, err := h.sysSvc.Get(userIDFrom(c), uint(id))
	if err != nil {
		if errors.Is(err, repository.ErrSystemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "体系不存在或无权访问"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败: " + err.Error()})
		return
	}
	system.ExportFooter = c.Query("footer")
	system.ExportHeader = c.Query("header")
	system.ExportTitle = c.Query("title")
	filename, content, err := h.expSvc.Export(system, format)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "导出失败: " + err.Error()})
		return
	}
	switch format {
	case model.ExportJSON:
		c.Header("Content-Type", "application/json; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
		c.String(http.StatusOK, content)
	case model.ExportTable:
		c.Header("Content-Type", "text/plain; charset=utf-8")
		c.Header("Content-Disposition", "attachment; filename=\""+filename+"\"")
		c.String(http.StatusOK, content)
	case model.ExportPDF:
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Header("Content-Disposition", "inline; filename=\""+filename+"\"")
		c.String(http.StatusOK, content)
	}
}

// PreviewTable 预览物价表（不作为附件下载）
// GET /api/v1/systems/:id/preview
func (h *ExportHandler) PreviewTable(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	system, err := h.sysSvc.Get(userIDFrom(c), uint(id))
	if err != nil {
		if errors.Is(err, repository.ErrSystemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "体系不存在或无权访问"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败: " + err.Error()})
		return
	}
	system.ExportFooter = c.Query("footer")
	system.ExportHeader = c.Query("header")
	system.ExportTitle = c.Query("title")
	_, content, _ := h.expSvc.Export(system, model.ExportTable)
	c.Header("Content-Type", "text/plain; charset=utf-8")
	c.String(http.StatusOK, content)
}

// PreviewHTML 预览可打印 HTML（用于浏览器另存为 PDF）
// GET /api/v1/systems/:id/html
func (h *ExportHandler) PreviewHTML(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	system, err := h.sysSvc.Get(userIDFrom(c), uint(id))
	if err != nil {
		if errors.Is(err, repository.ErrSystemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "体系不存在或无权访问"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败: " + err.Error()})
		return
	}
	system.ExportFooter = c.Query("footer")
	system.ExportHeader = c.Query("header")
	system.ExportTitle = c.Query("title")
	_, content, _ := h.expSvc.Export(system, model.ExportPDF)
	c.Header("Content-Type", "text/html; charset=utf-8")
	c.String(http.StatusOK, content)
}

// parseFormat 将字符串参数解析为导出格式枚举
func parseFormat(s string) (model.ExportFormat, error) {
	switch s {
	case "table", "":
		return model.ExportTable, nil
	case "json":
		return model.ExportJSON, nil
	case "pdf":
		return model.ExportPDF, nil
	default:
		return "", errors.New("不支持的导出格式: " + s)
	}
}
