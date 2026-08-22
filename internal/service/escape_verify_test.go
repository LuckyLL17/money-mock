package service

import (
	"encoding/json"
	"strings"
	"testing"

	"currency-generator/internal/model"
)

// 验证可打印 HTML 对不可信内容做转义，且不破坏页面结构或注入脚本。
func TestExportPrintableHTML_EscapesUntrusted(t *testing.T) {
	sys := &model.CurrencySystem{
		Name:         `<script>alert("x")</script>`,
		Description:  `a < b & c > "d" 'e'`,
		BaseUnit:     `铜<币>`,
		ExportTitle:  `</title><script>bad</script>`,
		ExportHeader: `<img src=x onerror=alert(1)>`,
		ExportFooter: `<footer>injected</footer>`,
		Currencies: []model.Currency{
			{Name: `<b>name</b>`, Symbol: `<s>`, Material: `m&`, Diameter: `d"`, Obverse: `o'`, Reverse: `r<`, AcceptedIn: `a>`},
		},
		ExchangeRates:  []model.ExchangeRate{{FromUnit: `<f`, ToUnit: `t>`, Rate: `1:1&`, Note: `n"`}},
		Products:       []model.Product{{Category: `c<`, Name: `n>`, Unit: `u&`, Region: `r"`, Quality: `q'`}},
		Services:       []model.ServiceItem{{Category: `c<`, Name: `n>`, Unit: `u&`, Region: `r"`}},
		Wages:          []model.Wage{{Occupation: `o<`, Includes: `i>`}},
		RealEstate:     []model.RealEstate{{Type: `t<`, Location: `l>`, Area: `a&`}},
		EconomicEvents: []model.EconomicEvent{{Type: `t<`, Name: `n>`, Magnitude: `m&`, Duration: `d"`, Impact: `i'`}},
		BlackMarket:    []model.BlackMarketItem{{Category: `c<`, Name: `n>`, RiskLevel: `r&`}},
	}
	s := &ExportService{}
	html := s.exportPrintableHTML(sys)

	// 1) 危险载荷不得作为真实标签落盘。
	for _, bad := range []string{"<script>", "<script ", "<img ", "<img>", "<footer>injected</footer>"} {
		if strings.Contains(html, bad) {
			t.Errorf("未转义的危险标签 %q 出现在 HTML 输出中", bad)
		}
	}
	// 2) 转义实体确实出现（不可信文本以纯文本形式呈现）。
	for _, want := range []string{"&lt;script&gt;", "&amp;", "&quot;", "&#39;", "&lt;b&gt;name&lt;/b&gt;"} {
		if !strings.Contains(html, want) {
			t.Errorf("缺少转义实体 %q", want)
		}
	}
	// 3) 页面结构完整：脚本按钮与各级标题保留。
	for _, want := range []string{
		`<button onclick="window.print()">`,
		"<h2>货币单位</h2>", "<h2>兑换关系</h2>", "<h2>商品价格</h2>",
		"<h2>服务价格</h2>", "<h2>工资水平</h2>", "<h2>土地房产</h2>",
		"<h2>经济情景</h2>", "<h2>黑市价格</h2>", "</body></html>",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("页面结构标记 %q 被破坏", want)
		}
	}
	// 4) <title> 只允许出现一次结构性的闭合标签（来自模板），payload 的 </title> 被中和为文本。
	if c := strings.Count(html, "</title>"); c != 1 {
		t.Errorf("</title> 出现 %d 次，期望 1 次（仅模板自身）", c)
	}
}

// 表格导出保持原用途：纯文本不 HTML 转义；JSON 由 encoding/json 保证结构安全。
func TestExportTablesAndJSON_Unchanged(t *testing.T) {
	// 体系名含 <，描述含原始 &，用于确认文本路径不添加 HTML 转义。
	sys := &model.CurrencySystem{Name: `<b>`, Description: `a & b`, BaseUnit: `u`, ExportFooter: `<f>`}
	s := &ExportService{}

	// 文本表格：原样保留体系名与原始 &，不做 HTML 转义。
	txt := s.exportTables(sys)
	if strings.Contains(txt, "&lt;") || strings.Contains(txt, "&amp;") || strings.Contains(txt, "&#39;") {
		t.Errorf("文本表格不应 HTML 转义，得到 %q", txt)
	}
	if !strings.Contains(txt, "<b>") || !strings.Contains(txt, "a & b") {
		t.Errorf("文本表格应原样保留不可信文本，得到 %q", txt)
	}

	// JSON：必须是合法 JSON，且字符串内的 < 被编码（encoding/json 默认行为），不可注入标签。
	js := s.exportJSON(sys)
	if !json.Valid([]byte(js)) {
		t.Errorf("JSON 输出非法: %q", js)
	}
	if strings.Contains(js, "<b>") || strings.Contains(js, "<script") {
		t.Errorf("JSON 字符串中出现原始标签，可能注入: %q", js)
	}
}
