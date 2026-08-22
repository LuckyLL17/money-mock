package service

import (
	"fmt"
	"math/rand"
	"strings"
	"sync/atomic"
	"time"

	"currency-generator/internal/model"
)

// Generator 货币体系生成引擎，根据文明风格产出整套体系数据。
//
// Generator 是并发安全的：它不持有任何随单次生成而变化的可变状态。
// - 随机源不共享：每次 Generate / GenerateSection 都构造独立的 *rand.Rand，
//   避免多个 HTTP 请求复用同一个随机源造成数据竞争与结果错乱。
// - 批次标识由原子计数器产生，全局单调递增且互不覆盖，落库后可追溯生成批次。
type Generator struct {
	// seedBase 为随机源的基准种子；为 0 时在构造期固定为启动纳秒时间戳，
	// 之后不再变化，保证进程内确定性基线。
	seedBase int64
	// callSeq 为并发生成调用的自增序号，用作每调用随机源的盐值，
	// 使两次并发生成即便在同一纳秒也产出不同序列。原子操作无锁，无数据竞争。
	callSeq atomic.Uint64
	// generationSeq 为全局生成批次计数，原子自增，保证多请求批次标识唯一。
	generationSeq atomic.Uint64
}

// NewGenerator 构造生成器实例。Generator 本身并发安全，无需多实例隔离。
// seed 仅作为随机基线，不影响并发安全性；进程内多次生成通过 callSeq 拉开随机序列。
func NewGenerator(seed int64) *Generator {
	if seed == 0 {
		seed = time.Now().UnixNano()
	}
	return &Generator{seedBase: seed}
}

// nextRand 为本次生成构造独立的随机源，避免与并发请求共享状态。
// 以 seedBase 为基线，叠加调用序号，保证并发调用互不重复。
func (g *Generator) nextRand() *rand.Rand {
	seq := g.callSeq.Add(1)
	seed := g.seedBase ^ int64(seq)
	return rand.New(rand.NewSource(seed))
}

// nextGenerationID 返回全局唯一、单调递增的生成批次标识，供落库与展示使用。
func (g *Generator) nextGenerationID() uint64 {
	return g.generationSeq.Add(1)
}

// Generate 生成完整的货币体系结构（不含 SystemID，由调用方回填）。
// 每次调用使用独立随机源与独立批次标识，多个 HTTP 请求可安全并发。
func (g *Generator) Generate(req *model.SystemGenerateRequest) *model.CurrencySystem {
	rnd := g.nextRand()
	generationID := g.nextGenerationID()
	profile, ok := profiles[req.Civilization]
	if !ok {
		profile = profiles["medieval_fantasy"]
	}
	radix := req.Radix
	if radix < 2 {
		radix = 10
	}
	count := req.CurrencyCount
	if count < 3 {
		count = 3 + rnd.Intn(4) // 3-6 种
	}
	if count > 6 {
		count = 6
	}
	system := &model.CurrencySystem{
		Civilization:    req.Civilization,
		BaseUnit:        profile.BaseUnitName,
		Radix:           radix,
		GenerationID:    generationID,
		GenerationLabel: fmt.Sprintf("generation-%d", generationID),
		Description:     g.buildDescription(rnd, profile, radix),
		LockedFields:    req.LockedFields,
	}
	if req.Name != "" {
		system.Name = req.Name
	} else {
		system.Name = profile.Name + "体系 #" + randomCode(rnd, 4)
	}
	system.Currencies = g.genCurrencies(rnd, profile, radix, count)
	system.ExchangeRates = g.genExchangeRates(profile, system.Currencies)
	system.Products = g.genProducts(rnd, profile, radix)
	system.Services = g.genServices(rnd, profile, radix)
	system.Wages = g.genWages(rnd, profile, radix)
	system.RealEstate = g.genRealEstate(rnd, profile, radix)
	system.EconomicEvents = g.genEvents(profile, radix)
	system.BlackMarket = g.genBlackMarket(rnd, profile, radix)
	return system
}

// GenerateSection 仅重新生成指定部分，用于局部刷新。
// 每次调用使用独立随机源与独立批次标识，多个 HTTP 请求可安全并发。
func (g *Generator) GenerateSection(civilization, section string, radix int) (interface{}, error) {
	rnd := g.nextRand()
	generationID := g.nextGenerationID()
	profile, ok := profiles[civilization]
	if !ok {
		return nil, fmt.Errorf("不支持的文明风格: %s（生成批次 %d）", civilization, generationID)
	}
	if radix < 2 {
		radix = 10
	}
	switch section {
	case "currencies":
		currencies := g.genCurrencies(rnd, profile, radix, 3+rnd.Intn(4))
		return currencies, nil
	case "products":
		return g.genProducts(rnd, profile, radix), nil
	case "services":
		return g.genServices(rnd, profile, radix), nil
	case "wages":
		return g.genWages(rnd, profile, radix), nil
	case "real_estate":
		return g.genRealEstate(rnd, profile, radix), nil
	case "economic_events":
		return g.genEvents(profile, radix), nil
	case "black_market":
		return g.genBlackMarket(rnd, profile, radix), nil
	default:
		return nil, fmt.Errorf("不支持的章节: %s", section)
	}
}

// genCurrencies 生成多层货币，按进位制反向构造面值
func (g *Generator) genCurrencies(rnd *rand.Rand, p civilizationProfile, radix, count int) []model.Currency {
	out := make([]model.Currency, 0, count)
	face := 1
	for i := 0; i < count; i++ {
		material := pick(rnd, p.Materials)
		name := g.pickName(rnd, p, i, count)
		diameter := fmt.Sprintf("%.1fcm", 1.8+rnd.Float64()*1.4)
		c := model.Currency{
			Name:       name,
			Symbol:     g.pickSymbol(p, i),
			Material:   material,
			FaceValue:  face,
			Diameter:   diameter,
			Obverse:    pick(rnd, p.ObverseMotif),
			Reverse:    pick(rnd, p.ReverseMotif),
			Edge:       pick(rnd, p.EdgePattern),
			AcceptedIn: pick(rnd, p.AcceptedIn),
			Sort:       i,
		}
		out = append(out, c)
		face *= radix
	}
	// 反转使最高面值在前
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 {
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// pickName 根据面值层级与文明风格组合货币名
func (g *Generator) pickName(rnd *rand.Rand, p civilizationProfile, level, total int) string {
	prefix := pick(rnd, p.CoinPrefix)
	if level == 0 {
		return p.BaseUnitName
	}
	if level == total-1 {
		return prefix + "精" + suffix(p.BaseUnitName)
	}
	tiers := []string{"大", "重", "宝", "王", "上"}
	return prefix + pick(rnd, tiers) + suffix(p.BaseUnitName)
}

func suffix(base string) string {
	if strings.HasSuffix(base, "币") {
		return base
	}
	return base + "币"
}

// pickSymbol 生成单字符或符号
func (g *Generator) pickSymbol(p civilizationProfile, level int) string {
	if level == 0 {
		return p.BaseUnitSym
	}
	chars := []rune(p.BaseUnitSym)
	if len(chars) > 0 {
		return string(chars[0]) + fmt.Sprintf("%d", level)
	}
	return fmt.Sprintf("u%d", level)
}

// genExchangeRates 生成相邻货币及跨层换算关系
func (g *Generator) genExchangeRates(p civilizationProfile, cs []model.Currency) []model.ExchangeRate {
	out := make([]model.ExchangeRate, 0, len(cs))
	for i := 0; i < len(cs); i++ {
		for j := i + 1; j < len(cs); j++ {
			lo, hi := cs[j], cs[i]
			rate := hi.FaceValue / lo.FaceValue
			out = append(out, model.ExchangeRate{
				FromUnit: hi.Name,
				ToUnit:   lo.Name,
				Rate:     fmt.Sprintf("1:%d", rate),
				Note:     "标准进位换算",
			})
		}
	}
	return out
}

// genProducts 生成商品价格表，在基础价格上叠加地区差异
func (g *Generator) genProducts(rnd *rand.Rand, p civilizationProfile, radix int) []model.Product {
	out := make([]model.Product, 0, len(p.ProductLib))
	for _, t := range p.ProductLib {
		price := jitter(rnd, t.Base)
		q := t.Quality
		if q == "" {
			q = "普通"
		}
		out = append(out, model.Product{
			Category: t.Category,
			Name:     t.Name,
			Price:    price,
			Unit:     t.Unit,
			Region:   t.Region,
			Quality:  q,
			Note:     productNote(p.Name, t.Category, radix),
		})
	}
	return out
}

// genServices 生成服务价格表
func (g *Generator) genServices(rnd *rand.Rand, p civilizationProfile, radix int) []model.ServiceItem {
	out := make([]model.ServiceItem, 0, len(p.ServiceLib))
	for _, t := range p.ServiceLib {
		out = append(out, model.ServiceItem{
			Category: t.Category,
			Name:     t.Name,
			Price:    jitter(rnd, t.Base),
			Unit:     t.Unit,
			Region:   t.Region,
			Note:     serviceNote(t.Category),
		})
	}
	return out
}

// genWages 生成工资水平表，与基础货币面值联动
func (g *Generator) genWages(rnd *rand.Rand, p civilizationProfile, radix int) []model.Wage {
	out := make([]model.Wage, 0, len(p.WageLib))
	for _, t := range p.WageLib {
		out = append(out, model.Wage{
			Occupation: t.Occupation,
			Monthly:    jitter(rnd, t.Base),
			Includes:   t.Includes,
			Note:       wageNote(t.Occupation),
		})
	}
	return out
}

// genRealEstate 生成房产土地价格表
func (g *Generator) genRealEstate(rnd *rand.Rand, p civilizationProfile, radix int) []model.RealEstate {
	out := make([]model.RealEstate, 0, len(p.RealEstateLib))
	for _, t := range p.RealEstateLib {
		out = append(out, model.RealEstate{
			Type:     t.Type,
			Location: t.Location,
			Price:    jitter(rnd, t.Base),
			Area:     t.Area,
			Note:     "城乡差异显著，边境再降一成",
		})
	}
	return out
}

// genEvents 生成经济情景事件
func (g *Generator) genEvents(p civilizationProfile, radix int) []model.EconomicEvent {
	out := make([]model.EconomicEvent, 0, len(p.EventLib))
	for _, t := range p.EventLib {
		out = append(out, model.EconomicEvent{
			Type:      t.Type,
			Name:      t.Name,
			Cause:     t.Cause,
			Magnitude: t.Magnitude,
			Duration:  t.Duration,
			Impact:    t.Impact,
		})
	}
	return out
}

// genBlackMarket 生成黑市价格表，价格通常高于正规渠道
func (g *Generator) genBlackMarket(rnd *rand.Rand, p civilizationProfile, radix int) []model.BlackMarketItem {
	out := make([]model.BlackMarketItem, 0, len(p.BlackMarketLib))
	for _, t := range p.BlackMarketLib {
		// 黑市价格上浮 1.5-3 倍
		price := jitter(rnd, int(float64(t.Base)*(1.5+rnd.Float64()*1.5)))
		out = append(out, model.BlackMarketItem{
			Category:  t.Category,
			Name:      t.Name,
			Price:     price,
			RiskLevel: t.RiskLevel,
			Note:      blackMarketNote(t.RiskLevel),
		})
	}
	return out
}

// buildDescription 生成体系描述文本
func (g *Generator) buildDescription(rnd *rand.Rand, p civilizationProfile, radix int) string {
	return fmt.Sprintf(
		"%s 经济体系，以 %s 为基础单位，采用 %d 进位制。货币流通于 %s 等地，"+
			"受文明风格影响显著：物价随地区与阶层浮动，工资水平与货币面值挂钩。",
		p.Name, p.BaseUnitName, radix, pick(rnd, p.AcceptedIn))
}

// productNote 商品备注生成器
func productNote(civ, category string, radix int) string {
	notes := map[string]string{
		"粮食":   "基础民生物资，价格随年成波动",
		"衣物":   "受织造工艺与材料影响",
		"工具":   "匠人出品，可议价",
		"日用品":  "消耗品，需求稳定",
		"奢侈品":  "进口或稀有，价格弹性大",
		"科技装备": "高价值低周转，议价空间大",
	}
	if n, ok := notes[category]; ok {
		return n
	}
	return "参考价格，可按地区调整"
}

func serviceNote(category string) string {
	switch category {
	case "住宿":
		return "含/不含餐食请提前确认"
	case "交通":
		return "含/不含保险需另行约定"
	case "医疗":
		return "不含后续康复费用"
	case "教育":
		return "按月或按课时计费"
	case "通信":
		return "含基础信道费"
	}
	return "参考价格"
}

func wageNote(occupation string) string {
	return "月薪为税前参考值"
}

func blackMarketNote(risk string) string {
	switch risk {
	case "低":
		return "查获概率低"
	case "中":
		return "需谨慎交易"
	case "高":
		return "高风险，建议中间人"
	case "极高":
		return "极高风险，重罪"
	}
	return "风险等级未知"
}

// pick 从切片中随机取一项
func pick(r *rand.Rand, s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[r.Intn(len(s))]
}

// jitter 在基准价上下浮动 10%
func jitter(r *rand.Rand, base int) int {
	if base <= 0 {
		return base
	}
	delta := float64(base) * 0.1
	v := float64(base) + (r.Float64()*2-1)*delta
	if v < 1 {
		v = 1
	}
	return int(v)
}

// randomCode 生成指定长度的数字编码
func randomCode(r *rand.Rand, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + r.Intn(10))
	}
	return string(b)
}
