package model

// SystemGenerateRequest 生成体系请求
type SystemGenerateRequest struct {
	Civilization  string   `json:"civilization" binding:"required"`
	Name          string   `json:"name"`
	Radix         int      `json:"radix"`
	CurrencyCount int      `json:"currency_count"`
	LockedFields  []string `json:"locked_fields"`
}

// RegenerateRequest 重新生成部分内容请求
type RegenerateRequest struct {
	Sections []string `json:"sections" binding:"required,min=1"`
}

// SystemUpdateRequest 编辑体系请求
// 使用指针以区分「未提交」与「清空」：nil 表示请求未携带该字段，保持原值不变；
// 非 nil（含空字符串）表示显式提交，按提交值写入。
type SystemUpdateRequest struct {
	Name        *string `json:"name"`
	Description *string `json:"description"`
}

// ExportFormat 导出格式枚举
type ExportFormat string

const (
	ExportTable ExportFormat = "table"
	ExportJSON  ExportFormat = "json"
	ExportPDF   ExportFormat = "pdf"
)

// SupportedCivilizations 支持的文明风格列表
var SupportedCivilizations = []string{
	"medieval_fantasy",
	"steampunk",
	"cyberpunk",
	"space_colony",
	"wasteland",
}
