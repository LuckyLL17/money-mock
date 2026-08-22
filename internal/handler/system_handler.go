package handler

import (
	"errors"
	"net/http"
	"strconv"

	"currency-generator/internal/model"
	"currency-generator/internal/repository"
	"currency-generator/internal/service"

	"github.com/gin-gonic/gin"
)

// SystemHandler 货币体系 HTTP 处理器，对接生成、查询、编辑、删除、局部重生成路由
type SystemHandler struct {
	svc *service.CurrencyService
}

// NewSystemHandler 构造体系处理器实例
func NewSystemHandler(svc *service.CurrencyService) *SystemHandler {
	return &SystemHandler{svc: svc}
}

// Generate 处理生成新体系请求
// POST /api/v1/systems/generate
func (h *SystemHandler) Generate(c *gin.Context) {
	var req model.SystemGenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数不合法: " + err.Error()})
		return
	}
	userID := userIDFrom(c)
	system, err := h.svc.Generate(userID, &req)
	if err != nil {
		if errors.Is(err, service.ErrInvalidCivilization) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "不支持的文明风格"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "生成失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusCreated, system)
}

// List 返回当前用户的体系列表
// GET /api/v1/systems
func (h *SystemHandler) List(c *gin.Context) {
	userID := userIDFrom(c)
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("size", "20"))
	systems, total, err := h.svc.List(userID, page, size)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{
		"items": systems,
		"total": total,
		"page":  page,
		"size":  size,
	})
}

// Get 返回体系详情
// GET /api/v1/systems/:id
func (h *SystemHandler) Get(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	system, err := h.svc.Get(userIDFrom(c), uint(id))
	if err != nil {
		if errors.Is(err, repository.ErrSystemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "体系不存在或无权访问"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "查询失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, system)
}

// Update 编辑体系主表字段
// PUT /api/v1/systems/:id
func (h *SystemHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	var req model.SystemUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数不合法: " + err.Error()})
		return
	}
	if err := h.svc.Update(userIDFrom(c), uint(id), &req); err != nil {
		if errors.Is(err, repository.ErrSystemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "体系不存在或无权访问"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已更新"})
}

// Delete 删除体系
// DELETE /api/v1/systems/:id
func (h *SystemHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	if err := h.svc.Delete(userIDFrom(c), uint(id)); err != nil {
		if errors.Is(err, repository.ErrSystemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "体系不存在或无权访问"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "删除失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已删除"})
}

// Regenerate 局部重新生成指定章节
// POST /api/v1/systems/:id/regenerate
func (h *SystemHandler) Regenerate(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	var req model.RegenerateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数不合法: " + err.Error()})
		return
	}
	req.Sections = append([]string(nil), req.Sections...)
	system, err := h.svc.Regenerate(userIDFrom(c), uint(id), &req)
	if err != nil {
		if errors.Is(err, repository.ErrSystemNotFound) {
			c.JSON(http.StatusNotFound, gin.H{"error": "体系不存在或无权访问"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "重生成失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, system)
}

// LockFields 更新锁定字段
// PUT /api/v1/systems/:id/lock
func (h *SystemHandler) LockFields(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "体系 ID 非法"})
		return
	}
	var body struct {
		Locked []string `json:"locked_fields"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "请求参数不合法: " + err.Error()})
		return
	}
	if err := h.svc.UpdateLockedFields(userIDFrom(c), uint(id), body.Locked); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "更新锁定失败: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "已更新锁定字段"})
}

// Civilizations 返回支持的文明风格列表
// GET /api/v1/systems/civilizations
func (h *SystemHandler) Civilizations(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": model.SupportedCivilizations})
}

// userIDFrom 从上下文提取用户 ID
func userIDFrom(c *gin.Context) uint {
	if v, ok := c.Get("userID"); ok {
		if id, ok2 := v.(uint); ok2 {
			return id
		}
	}
	return 0
}
