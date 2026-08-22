package service

import (
	"encoding/json"
	"fmt"
	"strings"

	"currency-generator/internal/model"
)

// ExportService 导出业务服务，将体系数据格式化为表格、JSON、可打印 HTML
type ExportService struct{}

// NewExportService 构造导出服务实例
func NewExportService() *ExportService {
	return &ExportService{}
}

// Export 根据格式分发导出
func (s *ExportService) Export(system *model.CurrencySystem, format model.ExportFormat) (string, string, error) {
	switch format {
	case model.ExportJSON:
		return "system.json", s.exportJSON(system), nil
	case model.ExportTable:
		return "system.txt", s.exportTables(system), nil
	case model.ExportPDF:
		return "system.html", s.exportPrintableHTML(system), nil
	default:
		return "", "", fmt.Errorf("unsupported format: %s", format)
	}
}

// exportJSON 将体系序列化为带缩进的 JSON 字符串
func (s *ExportService) exportJSON(system *model.CurrencySystem) string {
	b, err := json.MarshalIndent(system, "", "  ")
	if err != nil {
		return "{}"
	}
	return string(b)
}

// exportTables 输出纯文本表格，包含货币兑换表与按类别分组的物价表
func (s *ExportService) exportTables(system *model.CurrencySystem) string {
	var b strings.Builder
	b.WriteString("==================================================\n")
	b.WriteString(fmt.Sprintf("  %s — %s\n", system.Name, system.Civilization))
	b.WriteString("==================================================\n\n")
	b.WriteString(system.Description + "\n\n")
	b.WriteString("[货币单位]\n")
	fmt.Fprintf(&b, "%-12s %-8s %-10s %-10s %-10s\n", "名称", "符号", "材质", "面值", "直径")
	for _, c := range system.Currencies {
		fmt.Fprintf(&b, "%-12s %-8s %-10s %-10d %-10s\n", c.Name, c.Symbol, c.Material, c.FaceValue, c.Diameter)
	}
	b.WriteString("\n[兑换关系]\n")
	for _, r := range system.ExchangeRates {
		fmt.Fprintf(&b, "1 %s = %s %s   (%s)\n", r.FromUnit, trimRate(r.Rate), r.ToUnit, r.Note)
	}
	b.WriteString("\n[商品价格]\n")
	groupProducts(&b, system.Products)
	b.WriteString("\n[服务价格]\n")
	groupServices(&b, system.Services)
	b.WriteString("\n[工资水平]\n")
	fmt.Fprintf(&b, "%-16s %-10s %s\n", "职业", "月薪", "备注")
	for _, w := range system.Wages {
		fmt.Fprintf(&b, "%-16s %-10d %s\n", w.Occupation, w.Monthly, w.Includes)
	}
	b.WriteString("\n[土地房产]\n")
	fmt.Fprintf(&b, "%-12s %-12s %-12s %s\n", "类型", "位置", "面积", "价格")
	for _, r := range system.RealEstate {
		fmt.Fprintf(&b, "%-12s %-12s %-12s %d\n", r.Type, r.Location, r.Area, r.Price)
	}
	b.WriteString("\n[经济情景]\n")
	for _, e := range system.EconomicEvents {
		fmt.Fprintf(&b, "- %s（%s / %s / %s）：%s\n", e.Name, e.Type, e.Magnitude, e.Duration, e.Impact)
	}
	b.WriteString("\n[黑市价格]\n")
	fmt.Fprintf(&b, "%-12s %-20s %-8s %s\n", "类别", "名称", "风险", "价格")
	for _, b2 := range system.BlackMarket {
		fmt.Fprintf(&b, "%-12s %-20s %-8s %d\n", b2.Category, b2.Name, b2.RiskLevel, b2.Price)
	}
	return b.String()
}

// escapeHTML 转义不可信文本，使其在 HTML 上下文中作为纯文本安全呈现，
// 不会改变页面结构或触发脚本执行。体系名称、描述以及请求携带的页眉/页脚/标题
// 均为运行时数据，在生成可打印页面时统一经过此边界输出。
func escapeHTML(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		switch r {
		case '&':
			b.WriteString("&amp;")
		case '<':
			b.WriteString("&lt;")
		case '>':
			b.WriteString("&gt;")
		case '"':
			b.WriteString("&quot;")
		case '\'':
			b.WriteString("&#39;")
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}

// esc 将字符串先经 escapeHTML 转义再写入缓冲区，供 HTML 模板片段统一调用
func esc(b *strings.Builder, s string) {
	b.WriteString(escapeHTML(s))
}

// exportPrintableHTML 输出适合打印的 HTML 页面，用户可在浏览器另存为 PDF
func (s *ExportService) exportPrintableHTML(system *model.CurrencySystem) string {
	var b strings.Builder
	b.WriteString("<!DOCTYPE html><html lang=\"zh-CN\"><head><meta charset=\"utf-8\">")
	b.WriteString("<title>")
	esc(&b, system.ExportTitle+" "+system.Name)
	b.WriteString("</title>")
	b.WriteString("<style>")
	b.WriteString("body{font-family:'Songti SC',serif;max-width:900px;margin:0 auto;padding:24px;color:#222}")
	b.WriteString("h1{border-bottom:3px double #333;padding-bottom:8px}")
	b.WriteString("h2{margin-top:28px;border-left:6px solid #555;padding-left:10px}")
	b.WriteString("table{width:100%;border-collapse:collapse;margin:8px 0}")
	b.WriteString("th,td{border:1px solid #999;padding:6px 8px;text-align:left;font-size:14px}")
	b.WriteString("th{background:#eee}")
	b.WriteString("@media print{button{display:none}}")
	b.WriteString("</style></head><body>")
	b.WriteString("<button onclick=\"window.print()\">打印 / 另存为 PDF</button>")
	b.WriteString("<header>")
	esc(&b, system.ExportHeader)
	b.WriteString("</header>")
	b.WriteString("<h1>")
	esc(&b, system.Name)
	b.WriteString("</h1>")
	b.WriteString("<div class=\"export-title\">")
	esc(&b, system.ExportTitle)
	b.WriteString("</div>")
	b.WriteString("<p>")
	esc(&b, system.Description)
	b.WriteString("</p>")
	b.WriteString("<h2>货币单位</h2>")
	b.WriteString("<table><tr><th>名称</th><th>符号</th><th>材质</th><th>面值</th><th>直径</th><th>正面</th><th>背面</th><th>流通地</th></tr>")
	for _, c := range system.Currencies {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%d</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>",
			escapeHTML(c.Name), escapeHTML(c.Symbol), escapeHTML(c.Material), c.FaceValue, escapeHTML(c.Diameter), escapeHTML(c.Obverse), escapeHTML(c.Reverse), escapeHTML(c.AcceptedIn))
	}
	b.WriteString("</table>")
	b.WriteString("<h2>兑换关系</h2><table><tr><th>来源</th><th>目标</th><th>比例</th><th>说明</th></tr>")
	for _, r := range system.ExchangeRates {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>", escapeHTML(r.FromUnit), escapeHTML(r.ToUnit), escapeHTML(r.Rate), escapeHTML(r.Note))
	}
	b.WriteString("</table>")
	b.WriteString("<h2>商品价格</h2>")
	writeProductTable(&b, system.Products, system.BaseUnit)
	b.WriteString("<h2>服务价格</h2>")
	writeServiceTable(&b, system.Services, system.BaseUnit)
	b.WriteString("<h2>工资水平</h2><table><tr><th>职业</th><th>月薪</th><th>包含</th></tr>")
	for _, w := range system.Wages {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%d %s</td><td>%s</td></tr>", escapeHTML(w.Occupation), w.Monthly, escapeHTML(system.BaseUnit), escapeHTML(w.Includes))
	}
	b.WriteString("</table>")
	b.WriteString("<h2>土地房产</h2><table><tr><th>类型</th><th>位置</th><th>面积</th><th>价格</th></tr>")
	for _, r := range system.RealEstate {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%d %s</td></tr>", escapeHTML(r.Type), escapeHTML(r.Location), escapeHTML(r.Area), r.Price, escapeHTML(system.BaseUnit))
	}
	b.WriteString("</table>")
	b.WriteString("<h2>经济情景</h2><table><tr><th>类型</th><th>事件</th><th>幅度</th><th>持续</th><th>影响</th></tr>")
	for _, e := range system.EconomicEvents {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%s</td><td>%s</td></tr>", escapeHTML(e.Type), escapeHTML(e.Name), escapeHTML(e.Magnitude), escapeHTML(e.Duration), escapeHTML(e.Impact))
	}
	b.WriteString("</table>")
	b.WriteString("<h2>黑市价格</h2><table><tr><th>类别</th><th>名称</th><th>风险</th><th>价格</th></tr>")
	for _, bm := range system.BlackMarket {
		fmt.Fprintf(&b, "<tr><td>%s</td><td>%s</td><td>%s</td><td>%d %s</td></tr>", escapeHTML(bm.Category), escapeHTML(bm.Name), escapeHTML(bm.RiskLevel), bm.Price, escapeHTML(system.BaseUnit))
	}
	b.WriteString("</table>")
	b.WriteString("<footer>")
	esc(&b, system.ExportFooter)
	b.WriteString("</footer>")
	b.WriteString("<div class=\"export-footer\">")
	esc(&b, system.ExportFooter)
	b.WriteString("</div>")
	b.WriteString("</body></html>")
	return b.String()
}

// groupProducts 在文本缓冲区按类别分组输出商品
func groupProducts(b *strings.Builder, ps []model.Product) {
	categories := orderedCategories(ps)
	for _, cat := range categories {
		fmt.Fprintf(b, "  · %s\n", cat)
		for _, p := range ps {
			if p.Category != cat {
				continue
			}
			fmt.Fprintf(b, "      %-20s %d/ %-12s [%s]\n", p.Name, p.Price, p.Unit, p.Region)
		}
	}
}

// groupServices 在文本缓冲区按类别分组输出服务
func groupServices(b *strings.Builder, ss []model.ServiceItem) {
	cats := orderedServiceCategories(ss)
	for _, cat := range cats {
		fmt.Fprintf(b, "  · %s\n", cat)
		for _, s2 := range ss {
			if s2.Category != cat {
				continue
			}
			fmt.Fprintf(b, "      %-20s %d/ %-12s [%s]\n", s2.Name, s2.Price, s2.Unit, s2.Region)
		}
	}
}

// writeProductTable 在 HTML 缓冲区输出商品表格并按类别分段
func writeProductTable(b *strings.Builder, ps []model.Product, unit string) {
	cats := orderedCategories(ps)
	for _, cat := range cats {
		fmt.Fprintf(b, "<h3>%s</h3><table><tr><th>商品</th><th>价格(%s)</th><th>单位</th><th>地区</th><th>品质</th></tr>", escapeHTML(cat), escapeHTML(unit))
		for _, p := range ps {
			if p.Category != cat {
				continue
			}
			fmt.Fprintf(b, "<tr><td>%s</td><td>%d</td><td>%s</td><td>%s</td><td>%s</td></tr>",
				escapeHTML(p.Name), p.Price, escapeHTML(p.Unit), escapeHTML(p.Region), escapeHTML(p.Quality))
		}
		b.WriteString("</table>")
	}
}

// writeServiceTable 在 HTML 缓冲区输出服务表格
func writeServiceTable(b *strings.Builder, ss []model.ServiceItem, unit string) {
	cats := orderedServiceCategories(ss)
	for _, cat := range cats {
		fmt.Fprintf(b, "<h3>%s</h3><table><tr><th>服务</th><th>价格(%s)</th><th>单位</th><th>地区</th></tr>", escapeHTML(cat), escapeHTML(unit))
		for _, s2 := range ss {
			if s2.Category != cat {
				continue
			}
			fmt.Fprintf(b, "<tr><td>%s</td><td>%d</td><td>%s</td><td>%s</td></tr>",
				escapeHTML(s2.Name), s2.Price, escapeHTML(s2.Unit), escapeHTML(s2.Region))
		}
		b.WriteString("</table>")
	}
}

// orderedCategories 按出现顺序提取商品分类，保证去重
func orderedCategories(ps []model.Product) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ps))
	for _, p := range ps {
		if !seen[p.Category] {
			seen[p.Category] = true
			out = append(out, p.Category)
		}
	}
	return out
}

// orderedServiceCategories 按出现顺序提取服务分类
func orderedServiceCategories(ss []model.ServiceItem) []string {
	seen := map[string]bool{}
	out := make([]string, 0, len(ss))
	for _, s2 := range ss {
		if !seen[s2.Category] {
			seen[s2.Category] = true
			out = append(out, s2.Category)
		}
	}
	return out
}

// trimRate 去掉比例前缀 "1:" 方便纯数字展示
func trimRate(rate string) string {
	return strings.TrimPrefix(rate, "1:")
}
