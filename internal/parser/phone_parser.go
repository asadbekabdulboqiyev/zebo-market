package parser

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// Condition represents phone condition.
type Condition string

const (
	ConditionNew  Condition = "NEW"
	ConditionUsed Condition = "USED"
)

// ParseResult is the deterministic extraction output for a phone listing post.
type ParseResult struct {
	Brand          string    `json:"brand"`
	Model          string    `json:"model"`
	ModelCanonical string    `json:"model_canonical"`
	StorageGB      int       `json:"storage_gb,omitempty"`
	RAMGB          int       `json:"ram_gb,omitempty"`
	Condition      Condition `json:"condition"`
	BatteryHealth  *int      `json:"battery_health,omitempty"`
	HasBoxDocs     bool      `json:"has_box_docs"`
	IMEIRegistered *bool     `json:"imei_registered,omitempty"`
	PriceUSD       float64   `json:"price_usd,omitempty"`
	PriceUZS       float64   `json:"price_uzs,omitempty"`
	Color          string    `json:"color,omitempty"`
	Confidence     float64   `json:"confidence"` // 0..1 heuristic
	RawText        string    `json:"raw_text"`
	Warnings       []string  `json:"warnings,omitempty"`
}

// Parser holds normalized dictionaries. Stateless after construction; safe for concurrent use.
type Parser struct {
	brandAliases  map[string]string         // alias -> canonical brand
	modelPatterns map[string][]modelPattern // brand -> patterns
	colorAliases  map[string]string
}

type modelPattern struct {
	Regex     *regexp.Regexp
	Canonical string // canonical model name (without brand)
	Score     int    // prefer longer/more specific
}

func New() *Parser {
	p := &Parser{
		brandAliases:  map[string]string{},
		modelPatterns: map[string][]modelPattern{},
		colorAliases:  map[string]string{},
	}
	p.initBrands()
	p.initModels()
	p.initColors()
	return p
}

func (p *Parser) initBrands() {
	add := func(canonical string, aliases ...string) {
		for _, a := range aliases {
			p.brandAliases[normalizeToken(a)] = canonical
		}
		p.brandAliases[normalizeToken(canonical)] = canonical
	}
	add("Apple", "apple", "iphone", "ayfon", "ayphone", "айфон", "ipone", "ifone", "айфоне")
	add("Samsung", "samsung", "sam", "samsun", "самсунг", "galaxy", "galaksi")
	add("Xiaomi", "xiaomi", "mi", "ксiaomi", "сяоми", "ксиоми", "шаоми")
	add("Redmi", "redmi", "редми", "redme")
	add("POCO", "poco", "поко")
	add("Honor", "honor", "хонор", "xonor")
	add("Huawei", "huawei", "хуавей", "huavey")
	add("Google", "google", "pixel", "пиксель", "gogle")
	add("Vivo", "vivo", "виво")
	add("OPPO", "oppo", "оппо")
	add("Realme", "realme", "реалми", "realmi")
	add("Infinix", "infinix", "инфиникс")
	add("Tecno", "tecno", "текно")
	add("OnePlus", "oneplus", "one plus", "ванплас", "1+")
	add("Nothing", "nothing", "нотинг")
	add("Nokia", "nokia", "нокиа")
	add("Sony", "sony", "сони")
	add("Itel", "itel", "ител")
}

func (p *Parser) addModel(brand string, canonical string, aliases ...string) {
	for _, a := range aliases {
		pat := aliasToRegex(a)
		p.modelPatterns[brand] = append(p.modelPatterns[brand], modelPattern{
			Regex:     regexp.MustCompile(`(?i)(?:^|[^a-z0-9а-я])(` + pat + `)(?:[^a-z0-9а-я]|$)`),
			Canonical: canonical,
			Score:     len(canonical),
		})
	}
}

func (p *Parser) initModels() {
	// Apple iPhones (most specific first by score will be sorted)
	apple := []struct {
		c string
		a []string
	}{
		{"iPhone 16 Pro Max", []string{"iphone 16 pro max", "16 pro max", "айфон 16 про макс", "16promax"}},
		{"iPhone 16 Pro", []string{"iphone 16 pro", "16 pro", "айфон 16 про", "16pro"}},
		{"iPhone 16 Plus", []string{"iphone 16 plus", "16 plus", "16+", "айфон 16 плюс"}},
		{"iPhone 16", []string{"iphone 16", "айфон 16"}},
		{"iPhone 15 Pro Max", []string{"iphone 15 pro max", "15 pro max", "15promax", "айфон 15 про макс"}},
		{"iPhone 15 Pro", []string{"iphone 15 pro", "15 pro", "15pro", "айфон 15 про"}},
		{"iPhone 15 Plus", []string{"iphone 15 plus", "15 plus", "15+", "айфон 15 плюс"}},
		{"iPhone 15", []string{"iphone 15", "айфон 15"}},
		{"iPhone 14 Pro Max", []string{"iphone 14 pro max", "14 pro max", "14promax", "айфон 14 про макс"}},
		{"iPhone 14 Pro", []string{"iphone 14 pro", "14 pro", "14pro", "айфон 14 про"}},
		{"iPhone 14 Plus", []string{"iphone 14 plus", "14 plus", "14+", "айфон 14 плюс"}},
		{"iPhone 14", []string{"iphone 14", "айфон 14"}},
		{"iPhone 13 Pro Max", []string{"iphone 13 pro max", "13 pro max", "13promax", "айфон 13 про макс"}},
		{"iPhone 13 Pro", []string{"iphone 13 pro", "13 pro", "13pro", "айфон 13 про"}},
		{"iPhone 13 mini", []string{"iphone 13 mini", "13 mini", "13мини"}},
		{"iPhone 13", []string{"iphone 13", "айфон 13"}},
		{"iPhone 12 Pro Max", []string{"iphone 12 pro max", "12 pro max", "12promax"}},
		{"iPhone 12 Pro", []string{"iphone 12 pro", "12 pro", "12pro"}},
		{"iPhone 12 mini", []string{"iphone 12 mini", "12 mini"}},
		{"iPhone 12", []string{"iphone 12", "айфон 12"}},
		{"iPhone 11 Pro Max", []string{"iphone 11 pro max", "11 pro max", "11promax"}},
		{"iPhone 11 Pro", []string{"iphone 11 pro", "11 pro", "11pro"}},
		{"iPhone 11", []string{"iphone 11", "айфон 11"}},
		{"iPhone XS Max", []string{"iphone xs max", "xs max", "хс макс"}},
		{"iPhone XS", []string{"iphone xs", "xs", "хс"}},
		{"iPhone XR", []string{"iphone xr", "xr", "хр"}},
		{"iPhone X", []string{"iphone x", "айфон x", "айфон 10", "iphone 10"}},
		{"iPhone SE 2022", []string{"iphone se 2022", "se 2022", "se3", "se 3"}},
		{"iPhone SE 2020", []string{"iphone se 2020", "se 2020", "se2", "se 2"}},
		{"iPhone SE", []string{"iphone se", "se"}},
	}
	for _, m := range apple {
		p.addModel("Apple", m.c, m.a...)
	}

	// Samsung
	samsung := []struct {
		c string
		a []string
	}{
		{"Galaxy S24 Ultra", []string{"s24 ultra", "galaxy s24 ultra", "самсунг s24 ultra"}},
		{"Galaxy S24+", []string{"s24 plus", "s24\\+", "galaxy s24\\+", "s24 plus"}},
		{"Galaxy S24", []string{"s24", "galaxy s24"}},
		{"Galaxy S23 Ultra", []string{"s23 ultra", "galaxy s23 ultra"}},
		{"Galaxy S23+", []string{"s23 plus", "s23\\+", "galaxy s23\\+"}},
		{"Galaxy S23 FE", []string{"s23 fe", "galaxy s23 fe"}},
		{"Galaxy S23", []string{"s23", "galaxy s23"}},
		{"Galaxy S22 Ultra", []string{"s22 ultra"}},
		{"Galaxy S22+", []string{"s22 plus", "s22\\+"}},
		{"Galaxy S22", []string{"s22"}},
		{"Galaxy S21 Ultra", []string{"s21 ultra"}},
		{"Galaxy S21 FE", []string{"s21 fe"}},
		{"Galaxy S21+", []string{"s21 plus", "s21\\+"}},
		{"Galaxy S21", []string{"s21"}},
		{"Galaxy A55", []string{"a55", "galaxy a55"}},
		{"Galaxy A54", []string{"a54", "galaxy a54"}},
		{"Galaxy A53", []string{"a53", "galaxy a53"}},
		{"Galaxy A52", []string{"a52", "galaxy a52"}},
		{"Galaxy A35", []string{"a35", "galaxy a35"}},
		{"Galaxy A34", []string{"a34", "galaxy a34"}},
		{"Galaxy A25", []string{"a25", "galaxy a25"}},
		{"Galaxy A24", []string{"a24", "galaxy a24"}},
		{"Galaxy A15", []string{"a15", "galaxy a15"}},
		{"Galaxy A14", []string{"a14", "galaxy a14"}},
		{"Galaxy A13", []string{"a13", "galaxy a13"}},
		{"Galaxy A12", []string{"a12", "galaxy a12"}},
		{"Galaxy A05s", []string{"a05s", "a05 s"}},
		{"Galaxy A05", []string{"a05", "galaxy a05"}},
		{"Galaxy A04s", []string{"a04s"}},
		{"Galaxy A04", []string{"a04"}},
		{"Galaxy A03s", []string{"a03s"}},
		{"Galaxy A03", []string{"a03"}},
		{"Galaxy Note 20 Ultra", []string{"note 20 ultra", "note20 ultra"}},
		{"Galaxy Note 20", []string{"note 20", "note20"}},
		{"Galaxy Z Fold 5", []string{"z fold 5", "fold 5", "z fold5"}},
		{"Galaxy Z Fold 4", []string{"z fold 4", "fold 4"}},
		{"Galaxy Z Flip 5", []string{"z flip 5", "flip 5"}},
		{"Galaxy Z Flip 4", []string{"z flip 4", "flip 4"}},
	}
	for _, m := range samsung {
		p.addModel("Samsung", m.c, m.a...)
	}

	// Xiaomi / Redmi / POCO
	xiaomi := []struct {
		brand, c string
		a        []string
	}{
		{"Xiaomi", "14 Ultra", []string{"xiaomi 14 ultra", "14 ultra"}},
		{"Xiaomi", "14 Pro", []string{"xiaomi 14 pro", "14 pro"}},
		{"Xiaomi", "14", []string{"xiaomi 14"}},
		{"Xiaomi", "13T Pro", []string{"13t pro"}},
		{"Xiaomi", "13T", []string{"13t"}},
		{"Xiaomi", "13 Pro", []string{"xiaomi 13 pro"}},
		{"Xiaomi", "13", []string{"xiaomi 13"}},
		{"Xiaomi", "12 Pro", []string{"xiaomi 12 pro"}},
		{"Xiaomi", "12", []string{"xiaomi 12"}},
		{"Redmi", "Redmi Note 13 Pro+", []string{"redmi note 13 pro\\+", "note 13 pro plus", "note 13 pro\\+"}},
		{"Redmi", "Redmi Note 13 Pro", []string{"redmi note 13 pro", "note 13 pro"}},
		{"Redmi", "Redmi Note 13", []string{"redmi note 13", "note 13", "редми ноут 13", "редми note 13"}},
		{"Redmi", "Redmi Note 12 Pro+", []string{"redmi note 12 pro\\+", "note 12 pro plus", "note 12 pro\\+"}},
		{"Redmi", "Redmi Note 12 Pro", []string{"redmi note 12 pro", "note 12 pro"}},
		{"Redmi", "Redmi Note 12", []string{"redmi note 12", "note 12"}},
		{"Redmi", "Redmi Note 11 Pro", []string{"redmi note 11 pro", "note 11 pro"}},
		{"Redmi", "Redmi Note 11", []string{"redmi note 11", "note 11"}},
		{"Redmi", "Redmi Note 10 Pro", []string{"redmi note 10 pro", "note 10 pro"}},
		{"Redmi", "Redmi Note 10", []string{"redmi note 10", "note 10"}},
		{"Redmi", "Redmi Note 9 Pro", []string{"redmi note 9 pro", "note 9 pro"}},
		{"Redmi", "Redmi Note 9", []string{"redmi note 9", "note 9"}},
		{"Redmi", "Redmi Note 8 Pro", []string{"redmi note 8 pro", "note 8 pro"}},
		{"Redmi", "Redmi Note 8", []string{"redmi note 8", "note 8"}},
		{"Redmi", "Redmi 13C", []string{"redmi 13c", "13c"}},
		{"Redmi", "Redmi 12C", []string{"redmi 12c", "12c"}},
		{"Redmi", "Redmi 12", []string{"redmi 12"}},
		{"Redmi", "Redmi A3", []string{"redmi a3"}},
		{"Redmi", "Redmi A2", []string{"redmi a2"}},
		{"POCO", "POCO X6 Pro", []string{"poco x6 pro", "x6 pro"}},
		{"POCO", "POCO X6", []string{"poco x6", "x6"}},
		{"POCO", "POCO X5 Pro", []string{"poco x5 pro", "x5 pro"}},
		{"POCO", "POCO X5", []string{"poco x5", "x5"}},
		{"POCO", "POCO M5", []string{"poco m5", "m5"}},
		{"POCO", "POCO F5", []string{"poco f5", "f5"}},
	}
	for _, m := range xiaomi {
		p.addModel(m.brand, m.c, m.a...)
	}

	// Honor / Huawei / Google / others
	others := []struct {
		brand, c string
		a        []string
	}{
		{"Honor", "X9b", []string{"honor x9b", "x9b"}},
		{"Honor", "X8b", []string{"honor x8b", "x8b"}},
		{"Honor", "X7b", []string{"honor x7b", "x7b"}},
		{"Honor", "X6b", []string{"honor x6b", "x6b"}},
		{"Honor", "90", []string{"honor 90"}},
		{"Huawei", "P60 Pro", []string{"p60 pro"}},
		{"Huawei", "Nova 12i", []string{"nova 12i"}},
		{"Google", "Pixel 8 Pro", []string{"pixel 8 pro"}},
		{"Google", "Pixel 8", []string{"pixel 8"}},
		{"Google", "Pixel 7 Pro", []string{"pixel 7 pro"}},
		{"Google", "Pixel 7", []string{"pixel 7"}},
		{"Google", "Pixel 6 Pro", []string{"pixel 6 pro"}},
		{"Google", "Pixel 6", []string{"pixel 6"}},
	}
	for _, m := range others {
		p.addModel(m.brand, m.c, m.a...)
	}

	// Sort patterns by score desc so specific models match first.
	for b := range p.modelPatterns {
		sort.Slice(p.modelPatterns[b], func(i, j int) bool {
			return p.modelPatterns[b][i].Score > p.modelPatterns[b][j].Score
		})
	}
}

func (p *Parser) initColors() {
	colors := map[string][]string{
		"black":       {"black", "qora", "черный", "чёрный", "qora rang"},
		"white":       {"white", "oq", "белый"},
		"gold":        {"gold", "oltin", "золотой", "золото", "tilla"},
		"silver":      {"silver", "kumush", "серебристый", "серебро"},
		"blue":        {"blue", "ko'k", "kok", "синий"},
		"green":       {"green", "yashil", "зеленый", "зелёный"},
		"red":         {"red", "qizil", "красный"},
		"purple":      {"purple", "binafsha", "фиолетовый", "siqhr"},
		"pink":        {"pink", "pushti", "розовый"},
		"graphite":    {"graphite", "grafit", "графит"},
		"sierra blue": {"sierra blue", "sierra"},
		"natural":     {"natural titanium", "natural", "titanium natural"},
		"desert":      {"desert titanium", "desert"},
		"midnight":    {"midnight"},
		"starlight":   {"starlight"},
	}
	for canon, aliases := range colors {
		for _, a := range aliases {
			p.colorAliases[normalizeToken(a)] = canon
		}
	}
}

func aliasToRegex(alias string) string {
	// alias is already a simple string; escape regex meta then allow flexible spaces
	s := regexp.QuoteMeta(strings.ToLower(alias))
	s = strings.ReplaceAll(s, "\\ ", `\s+`)
	s = strings.ReplaceAll(s, " ", `\s+`)
	return s
}

func normalizeToken(s string) string {
	s = strings.ToLower(strings.TrimSpace(s))
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.ReplaceAll(s, "`", "'")
	s = strings.ReplaceAll(s, "ё", "е")
	return s
}

func normalizeText(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.ReplaceAll(s, "’", "'")
	s = strings.ReplaceAll(s, "`", "'")
	s = strings.ReplaceAll(s, "ё", "е")
	s = strings.ReplaceAll(s, "Ё", "Е")
	// keep newlines as spaces
	s = strings.ReplaceAll(s, "\n", " ")
	s = strings.ReplaceAll(s, "\r", " ")
	// collapse spaces
	return strings.Join(strings.Fields(s), " ")
}

// Parse extracts phone listing fields from a raw Telegram channel post.
func (p *Parser) Parse(raw string) ParseResult {
	res := ParseResult{
		RawText:   raw,
		Condition: ConditionUsed, // default in UZ market unless stated otherwise
	}
	text := normalizeText(raw)
	lower := strings.ToLower(text)

	res.Brand = p.detectBrand(lower)
	res.Model = p.detectModel(lower, res.Brand)

	// If model found but brand missing, infer brand from model.
	if res.Brand == "" && res.Model != "" {
		res.Brand = inferBrandFromModel(res.Model)
	}
	// If brand is Apple but model missing, try to detect generic iPhone model
	if res.Brand == "Apple" && res.Model == "" {
		res.Model = p.detectModel(lower, "Apple")
	}

	res.ModelCanonical = buildCanonical(res.Brand, res.Model)
	res.StorageGB = detectStorage(lower)
	res.RAMGB = detectRAM(lower, res.StorageGB)
	res.Condition = detectCondition(lower)
	res.BatteryHealth = detectBattery(lower)
	res.HasBoxDocs = detectBoxDocs(lower)
	res.IMEIRegistered = detectIMEI(lower)
	res.Color = p.detectColor(lower)

	usd, uzs := detectPrice(lower)
	res.PriceUSD = usd
	res.PriceUZS = uzs

	res.Confidence = computeConfidence(res)
	res.Warnings = validate(res)
	return res
}

func (p *Parser) detectBrand(lower string) string {
	// Prefer specific sub-brands when present (common in UZ posts: "Xiaomi Redmi Note 13")
	if containsWordLike(lower, "redmi") || containsWordLike(lower, "редми") {
		return "Redmi"
	}
	if containsWordLike(lower, "poco") || containsWordLike(lower, "поко") {
		return "POCO"
	}
	// Check explicit brand aliases. Prefer longer aliases to avoid "mi" false positives.
	type kv struct {
		alias string
		brand string
	}
	var items []kv
	for a, b := range p.brandAliases {
		items = append(items, kv{a, b})
	}
	sort.Slice(items, func(i, j int) bool { return len(items[i].alias) > len(items[j].alias) })
	for _, it := range items {
		// For very short aliases like "mi", require word boundary and avoid "xiaomi" confusion.
		if len(it.alias) <= 2 {
			if hasWord(lower, it.alias) {
				// "mi" should not match inside "redmi"/"xiaomi" - hasWord handles boundaries.
				// But also avoid matching "mi" when it's part of model like "mini" (hasWord covers).
				// Skip "mi" -> Xiaomi if redmi already handled above; also avoid "mi" alone when it's 'mini'
				return it.brand
			}
			continue
		}
		if containsWordLike(lower, it.alias) {
			return it.brand
		}
	}
	return ""
}

func (p *Parser) detectModel(lower string, brand string) string {
	if brand != "" {
		if pats, ok := p.modelPatterns[brand]; ok {
			for _, pat := range pats {
				if pat.Regex.MatchString(lower) {
					return pat.Canonical
				}
			}
		}
	}
	// Fallback: search all brands, prefer highest score.
	type hit struct {
		model string
		score int
	}
	var best *hit
	for _, pats := range p.modelPatterns {
		for _, pat := range pats {
			if pat.Regex.MatchString(lower) {
				if best == nil || pat.Score > best.score {
					h := hit{model: pat.Canonical, score: pat.Score}
					best = &h
				}
			}
		}
	}
	if best != nil {
		return best.model
	}
	return ""
}

func inferBrandFromModel(model string) string {
	m := strings.ToLower(model)
	switch {
	case strings.HasPrefix(m, "iphone"):
		return "Apple"
	case strings.HasPrefix(m, "galaxy"):
		return "Samsung"
	case strings.HasPrefix(m, "redmi"):
		return "Redmi"
	case strings.HasPrefix(m, "poco"):
		return "POCO"
	case strings.HasPrefix(m, "pixel"):
		return "Google"
	case strings.HasPrefix(m, "honor") || strings.HasPrefix(m, "x9") || strings.HasPrefix(m, "x8") || strings.HasPrefix(m, "x7") || strings.HasPrefix(m, "x6"):
		return "Honor"
	default:
		return ""
	}
}

func buildCanonical(brand, model string) string {
	brand = strings.TrimSpace(brand)
	model = strings.TrimSpace(model)
	if brand == "" && model == "" {
		return ""
	}
	// Avoid duplicating brand when model already starts with brand (e.g. "Redmi Note 12", brand "Redmi")
	lb := strings.ToLower(brand)
	lm := strings.ToLower(model)
	full := model
	if brand != "" && !strings.HasPrefix(lm, lb+" ") && lm != lb {
		full = brand + " " + model
	}
	return strings.ToLower(strings.Join(strings.Fields(full), " "))
}

func (p *Parser) detectColor(lower string) string {
	// longest alias first
	type kv struct{ a, c string }
	var items []kv
	for a, c := range p.colorAliases {
		items = append(items, kv{a, c})
	}
	sort.Slice(items, func(i, j int) bool { return len(items[i].a) > len(items[j].a) })
	for _, it := range items {
		if containsWordLike(lower, it.a) {
			return it.c
		}
	}
	return ""
}

var (
	reStorage         = regexp.MustCompile(`(?i)\b(64|128|256|512|1024)\s*(?:gb|gб|гб|gbb)\b|(\b1\s*tb\b|\b1\s*тб\b)|\b(64|128|256|512|1024)\b`)
	reRAMSlashStorage = regexp.MustCompile(`(?i)\b(\d{1,2})\s*/\s*(64|128|256|512|1024|1tb|1тб)\b`)
	reRAMExplicit     = regexp.MustCompile(`(?i)\b(\d{1,2})\s*(?:gb|гб)\s*(?:ram|рам|ozu|озу|operativ|оператив)\b`)
	reBattery         = regexp.MustCompile(`(?i)(?:batareya|batareyka|bat[.\s]?|akb|акб|battery|батарея|батарейка|sog['']?ligi|sogligi|здоровье)?\s*[:\-]?\s*(\d{2,3})\s*%`)
	reBatteryAlt      = regexp.MustCompile(`(?i)(\d{2,3})\s*%\s*(?:batareya|bat|akb|акб|battery|батарея|sog|здоровье)`)
	rePriceUSD        = regexp.MustCompile(`(?i)(?:\$|usd|dollar|доллар|do'llar|dollar)\s*([0-9][0-9\s.,]{1,8})|([0-9][0-9\s.,]{1,8})\s*(?:\$|usd|dollar|доллар|do'llar|у\.?е\.?)`)
	rePriceUZS        = regexp.MustCompile(`(?i)([0-9][0-9\s.,]{4,14})\s*(?:so'?m|som|sum|сум|uzs|сўм)\b`)
	rePriceMln        = regexp.MustCompile(`(?i)([0-9]+(?:[.,][0-9]+)?)\s*(?:mln|million|млн)\b`)
	reIMEIOk          = regexp.MustCompile(`(?i)\b(imei\s*(?:o['']?tgan|otgan|ok|clean|toza|чистый|проходит|yaxshi)|imeisi\s*(?:o['']?tgan|ok|toza))\b`)
	reIMEIBad         = regexp.MustCompile(`(?i)\b(imei\s*(?:yo['']?q|yoq|bad|qora|black|blok|block|проблем))\b`)
)

func detectStorage(lower string) int {
	// Prefer RAM/Storage combo like 8/256
	if m := reRAMSlashStorage.FindStringSubmatch(lower); len(m) == 3 {
		return parseStorageToken(m[2])
	}
	// find plausible storage token
	matches := reStorage.FindAllStringSubmatchIndex(lower, -1)
	best := 0
	for _, loc := range matches {
		// extract matched token
		full := lower[loc[0]:loc[1]]
		val := 0
		switch {
		case strings.Contains(full, "1tb") || strings.Contains(full, "1тб"):
			val = 1024
		default:
			// get digits
			digits := regexp.MustCompile(`\d+`).FindString(full)
			val, _ = strconv.Atoi(digits)
		}
		if val != 64 && val != 128 && val != 256 && val != 512 && val != 1024 {
			continue
		}
		// Reject if followed by % (battery)
		after := ""
		if loc[1] < len(lower) {
			after = strings.TrimSpace(lower[loc[1]:min(len(lower), loc[1]+4)])
		}
		if strings.HasPrefix(after, "%") {
			continue
		}
		// Bare 64 is ambiguous; accept only if explicit gb or appears next to model-like context
		hasGB := regexp.MustCompile(`(?i)(gb|gб|гб|tb|тб)`).MatchString(full)
		if val == 64 && !hasGB {
			// accept if preceded by model token (xr/11/12/etc) or by space and not a battery keyword nearby
			ctx := contextAround(lower, loc[0], loc[1], 25)
			if hasAny(ctx, "batareya", "akb", "battery", "батар") {
				continue
			}
			// common: "XR 64", "11 64"
			// allow
		}
		if val > best {
			best = val
		}
		// For exact gb-marked tokens, prefer them even if smaller? no, keep max.
		_ = hasGB
	}
	// If both 64 and larger found, larger wins. If only 64 found, ensure it's not battery.
	if best == 64 {
		// if there is "64%" anywhere, and no "64gb", be cautious
		if regexp.MustCompile(`(?i)\b64\s*%`).MatchString(lower) && !regexp.MustCompile(`(?i)\b64\s*(?:gb|gб|гб)\b`).MatchString(lower) {
			// but "XR 64 64%" unlikely; still prefer explicit gb
			// keep 64 only if no percent form matched our location
		}
	}
	return best
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func parseStorageToken(tok string) int {
	tok = strings.ToLower(strings.TrimSpace(tok))
	if tok == "1tb" || tok == "1тб" {
		return 1024
	}
	v, _ := strconv.Atoi(tok)
	return v
}

func detectRAM(lower string, storageGB int) int {
	// pattern 8/256
	if m := reRAMSlashStorage.FindStringSubmatch(lower); len(m) == 3 {
		ram, _ := strconv.Atoi(m[1])
		st := parseStorageToken(m[2])
		if st > 0 && ram > 0 && ram <= 24 {
			// sanity: ram should be less than storage
			if storageGB == 0 || st == storageGB || storageGB > 0 {
				return ram
			}
		}
	}
	if m := reRAMExplicit.FindStringSubmatch(lower); len(m) == 2 {
		ram, _ := strconv.Atoi(m[1])
		if ram > 0 && ram <= 24 {
			return ram
		}
	}
	return 0
}

func detectCondition(lower string) Condition {
	// NEW indicators
	newWords := []string{
		"yangi", "новый", "новая", "new", "zavod", "завод", "запечатанный", "zapechataniy", "muhrlangan", "birlamchi", "ne raspochatan",
	}
	for _, w := range newWords {
		if containsWordLike(lower, w) {
			return ConditionNew
		}
	}
	// USED indicators (default, but detect explicitly)
	usedWords := []string{
		"b/u", "b.u", "bu", "used", "ishlatilgan", "б/у", "бу", "idealdek", "ideal", "хороший", "yaxshi holat", "eski", "state b/u",
	}
	for _, w := range usedWords {
		if containsWordLike(lower, w) {
			return ConditionUsed
		}
	}
	return ConditionUsed
}

func detectBattery(lower string) *int {
	// Prefer explicit "batareya 91%" / "91% batareya"
	if m := reBatteryAlt.FindStringSubmatch(lower); len(m) == 2 {
		v, err := strconv.Atoi(m[1])
		if err == nil && v >= 0 && v <= 100 {
			return &v
		}
	}
	// General: number% that is in battery range. Avoid matching price-like "100% original".
	matches := reBattery.FindAllStringSubmatchIndex(lower, -1)
	for _, loc := range matches {
		// loc[2]:loc[3] is group 1 (number)
		numStr := lower[loc[2]:loc[3]]
		v, err := strconv.Atoi(numStr)
		if err != nil || v < 50 || v > 100 {
			continue
		}
		// ensure this % is not "100% original" without battery context? accept 50-100 as battery when near battery keywords
		// but our regex already optionally matches battery keyword before. Also accept plain "91%" if it's in plausible range and no other meaning.
		// Exclude cases where it's clearly not battery (e.g. "100% toza") by checking surrounding words
		ctx := contextAround(lower, loc[0], loc[1], 20)
		if strings.Contains(ctx, "original") || strings.Contains(ctx, "оригинал") || strings.Contains(ctx, "toza") {
			// "100% original" - only treat as battery if battery keyword present
			if !hasAny(ctx, "batareya", "bat", "akb", "акб", "battery", "батар", "sog") {
				continue
			}
		}
		return &v
	}
	// Fallback: any NN% in 70-100 range
	plain := regexp.MustCompile(`(?i)\b(1[0-9]{2}|[5-9][0-9])\s*%`).FindAllStringSubmatch(lower, -1)
	for _, m := range plain {
		v, _ := strconv.Atoi(m[1])
		if v >= 70 && v <= 100 {
			ctx := contextAround(lower, strings.Index(lower, m[0]), strings.Index(lower, m[0])+len(m[0]), 15)
			if hasAny(ctx, "original", "оригинал", "skidka", "скидка") && !hasAny(ctx, "bat", "akb", "batareya", "батар") {
				continue
			}
			return &v
		}
	}
	return nil
}

func detectBoxDocs(lower string) bool {
	boxWords := []string{"karobka", "korobka", "quti", "коробка", "box", "karobkasi", "korobkasi"}
	docWords := []string{"dok", "dokument", "document", "hujjat", "документ", "доки", "guvohnoma", "chek", "чек"}
	hasBox := false
	hasDoc := false
	for _, w := range boxWords {
		if containsWordLike(lower, w) {
			hasBox = true
			break
		}
	}
	for _, w := range docWords {
		if containsWordLike(lower, w) {
			hasDoc = true
			break
		}
	}
	// "karobka dok bor" => both; but even one of them is meaningful signal.
	// Also "komplekt" / "полный комплект"
	if containsWordLike(lower, "komplekt") || containsWordLike(lower, "комплект") || containsWordLike(lower, "full set") {
		return true
	}
	return hasBox || hasDoc
}

func detectIMEI(lower string) *bool {
	if reIMEIBad.MatchString(lower) {
		v := false
		return &v
	}
	if reIMEIOk.MatchString(lower) {
		v := true
		return &v
	}
	return nil
}

func detectPrice(lower string) (usd float64, uzs float64) {
	// USD patterns
	usdMatches := rePriceUSD.FindAllStringSubmatch(lower, -1)
	for _, m := range usdMatches {
		raw := m[1]
		if raw == "" {
			raw = m[2]
		}
		v := parseNumber(raw)
		if v >= 20 && v <= 5000 { // plausible USD phone price
			usd = v
			break
		}
	}
	// UZS mln
	if m := rePriceMln.FindStringSubmatch(lower); len(m) == 2 {
		v := parseNumber(m[1])
		if v > 0 && v < 100 { // e.g. 9.5 mln
			uzs = v * 1_000_000
		}
	}
	// UZS explicit
	if uzs == 0 {
		uzsMatches := rePriceUZS.FindAllStringSubmatch(lower, -1)
		for _, m := range uzsMatches {
			v := parseNumber(m[1])
			if v >= 100000 && v <= 100_000_000 {
				uzs = v
				break
			}
		}
	}
	// Bare large number (e.g. 9500000) - common in UZ posts
	if usd == 0 && uzs == 0 {
		bare := regexp.MustCompile(`(?i)(?:^|[^\d])([0-9]{7,9})(?:[^\d]|$)`).FindAllStringSubmatch(lower, -1)
		for _, m := range bare {
			v := parseNumber(m[1])
			if v >= 500_000 && v <= 100_000_000 {
				uzs = v
				break
			}
		}
	}
	// Bare small number like "720" at end could be USD but risky; only if $ context nearby or typical range
	if usd == 0 && uzs == 0 {
		bareSmall := regexp.MustCompile(`(?i)(?:^|[^\d])([2-9][0-9]{2}|[1-4][0-9]{3})(?:[^\d]|$)`).FindAllStringSubmatch(lower, -1)
		for _, m := range bareSmall {
			v := parseNumber(m[1])
			// avoid confusing with storage/battery/model numbers by checking context
			idx := strings.Index(lower, m[0])
			ctx := contextAround(lower, idx, idx+len(m[0]), 10)
			// if number is a known storage/battery value in that context, skip
			if v == 128 || v == 256 || v == 512 {
				// could be storage; skip unless has $/price hint
				if !hasAny(ctx, "$", "usd", "dollar", "narx", "цена", "price") {
					continue
				}
			}
			if v >= 100 && v <= 3000 && hasAny(lower, "$", "usd", "dollar", "narx", "цена", "price", "so'm", "som", "сум") {
				// if som context, treat as thousands? no, ambiguous. Prefer USD when in dollar range and price keyword exists.
				if hasAny(lower, "$", "usd", "dollar") {
					usd = v
					break
				}
			}
		}
	}
	return usd, uzs
}

func parseNumber(s string) float64 {
	s = strings.TrimSpace(s)
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ReplaceAll(s, "\u00a0", "")
	s = strings.ReplaceAll(s, ",", ".")
	// handle 9.500.000 (thousand separators) - if more than one dot, remove all dots
	if strings.Count(s, ".") > 1 {
		s = strings.ReplaceAll(s, ".", "")
	}
	v, _ := strconv.ParseFloat(s, 64)
	return v
}

func containsWordLike(haystack, needle string) bool {
	needle = strings.ToLower(strings.TrimSpace(needle))
	if needle == "" {
		return false
	}
	if strings.Contains(needle, " ") || strings.Contains(needle, "/") || strings.Contains(needle, "+") {
		return strings.Contains(haystack, needle)
	}
	return hasWord(haystack, needle)
}

func hasWord(haystack, word string) bool {
	// word boundary: non-letter/digit on both sides
	i := 0
	for {
		idx := strings.Index(haystack[i:], word)
		if idx < 0 {
			return false
		}
		idx += i
		beforeOK := idx == 0 || !isWordChar(rune(haystack[idx-1]))
		afterIdx := idx + len(word)
		afterOK := afterIdx >= len(haystack) || !isWordChar(rune(haystack[afterIdx]))
		if beforeOK && afterOK {
			return true
		}
		i = idx + 1
		if i >= len(haystack) {
			return false
		}
	}
}

func isWordChar(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}

func hasAny(s string, subs ...string) bool {
	for _, sub := range subs {
		if strings.Contains(s, strings.ToLower(sub)) {
			return true
		}
	}
	return false
}

func contextAround(s string, start, end, radius int) string {
	if start < 0 {
		start = 0
	}
	if end > len(s) {
		end = len(s)
	}
	lo := start - radius
	if lo < 0 {
		lo = 0
	}
	hi := end + radius
	if hi > len(s) {
		hi = len(s)
	}
	return s[lo:hi]
}

func computeConfidence(r ParseResult) float64 {
	score := 0.0
	if r.Brand != "" {
		score += 0.25
	}
	if r.Model != "" {
		score += 0.30
	}
	if r.StorageGB > 0 {
		score += 0.10
	}
	if r.PriceUSD > 0 || r.PriceUZS > 0 {
		score += 0.25
	}
	// Condition is meaningful only when we actually parsed a phone.
	if r.Brand != "" || r.Model != "" || r.PriceUSD > 0 || r.PriceUZS > 0 {
		score += 0.05
	}
	if r.BatteryHealth != nil {
		score += 0.05
	}
	if score > 1 {
		score = 1
	}
	return score
}

func validate(r ParseResult) []string {
	var w []string
	if r.Brand == "" {
		w = append(w, "brand_not_detected")
	}
	if r.Model == "" {
		w = append(w, "model_not_detected")
	}
	if r.PriceUSD == 0 && r.PriceUZS == 0 {
		w = append(w, "price_not_detected")
	}
	if r.BatteryHealth != nil && (*r.BatteryHealth < 0 || *r.BatteryHealth > 100) {
		w = append(w, "battery_out_of_range")
	}
	return w
}

// NormalizeModelName exposes canonicalization for external use (search normalization).
func NormalizeModelName(s string) string {
	s = normalizeText(s)
	s = strings.ToLower(s)
	// common aliases
	replacer := strings.NewReplacer(
		"айфон", "iphone",
		"ayfon", "iphone",
		"ayphone", "iphone",
		"ifone", "iphone",
		"самсунг", "samsung",
		"редми", "redmi",
		"поко", "poco",
		"пиксель", "pixel",
		"хс макс", "xs max",
		"хс", "xs",
		"хр", "xr",
	)
	s = replacer.Replace(s)
	s = strings.Join(strings.Fields(s), " ")
	return s
}

// FormatPriceUZS formats price for display.
func FormatPriceUZS(v float64) string {
	if v <= 0 {
		return ""
	}
	return fmt.Sprintf("%.0f so'm", v)
}
