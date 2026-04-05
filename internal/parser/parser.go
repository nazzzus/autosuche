package parser

import (
	"regexp"
	"strconv"
	"strings"

	"github.com/nazzzus/autosuche/internal/model"
)

// knownBrands maps lowercase brand aliases to canonical brand names.
var knownBrands = map[string]string{
	"bmw": "BMW", "mercedes": "Mercedes-Benz", "mercedes-benz": "Mercedes-Benz",
	"benz": "Mercedes-Benz", "mb": "Mercedes-Benz", "merc": "Mercedes-Benz",
	"vw": "VW", "volkswagen": "VW", "audi": "Audi", "porsche": "Porsche",
	"opel": "Opel", "ford": "Ford", "tesla": "Tesla", "toyota": "Toyota",
	"hyundai": "Hyundai", "kia": "Kia", "skoda": "Skoda", "škoda": "Skoda",
	"seat": "Seat", "cupra": "Cupra", "renault": "Renault", "peugeot": "Peugeot",
	"citroen": "Citroen", "citroën": "Citroen", "fiat": "Fiat", "volvo": "Volvo",
	"mazda": "Mazda", "nissan": "Nissan", "honda": "Honda", "suzuki": "Suzuki",
	"mitsubishi": "Mitsubishi", "subaru": "Subaru", "lexus": "Lexus",
	"dacia": "Dacia", "mini": "Mini", "smart": "Smart", "jaguar": "Jaguar",
	"land rover": "Land Rover", "landrover": "Land Rover",
	"man": "MAN", "iveco": "IVECO", "daf": "DAF", "scania": "Scania",
}

// knownModels maps lowercase model aliases to canonical names.
var knownModels = map[string]string{
	"3er": "3er", "5er": "5er", "1er": "1er", "7er": "7er", "x1": "X1",
	"x3": "X3", "x5": "X5", "x6": "X6",
	"a-klasse": "A-Klasse", "b-klasse": "B-Klasse", "c-klasse": "C-Klasse",
	"e-klasse": "E-Klasse", "s-klasse": "S-Klasse", "sprinter": "Sprinter",
	"vito": "Vito", "citan": "Citan",
	"golf": "Golf", "passat": "Passat", "polo": "Polo", "tiguan": "Tiguan",
	"touran": "Touran", "t-roc": "T-Roc", "transporter": "Transporter",
	"crafter": "Crafter", "caddy": "Caddy",
	"a3": "A3", "a4": "A4", "a6": "A6", "q3": "Q3", "q5": "Q5", "q7": "Q7",
	"corsa": "Corsa", "astra": "Astra", "insignia": "Insignia", "mokka": "Mokka",
	"model 3": "Model 3", "model y": "Model Y", "model s": "Model S",
	"focus": "Focus", "fiesta": "Fiesta", "transit": "Transit", "kuga": "Kuga",
	"octavia": "Octavia", "fabia": "Fabia", "superb": "Superb", "kodiaq": "Kodiaq",
	"leon": "Leon", "ibiza": "Ibiza", "ateca": "Ateca",
	"rav4": "RAV4", "corolla": "Corolla", "yaris": "Yaris",
	"ioniq": "IONIQ 5", "ioniq 5": "IONIQ 5", "ioniq5": "IONIQ 5",
	"taycan": "Taycan", "cayenne": "Cayenne", "macan": "Macan",
	"kangoo": "Kangoo", "daily": "Daily", "boxer": "Boxer", "ducato": "Ducato",
	"tge": "TGE",
}

// cityAliases maps informal city references to canonical names.
var cityAliases = map[string]string{
	"hh": "Hamburg", "hb": "Bremen", "b": "Berlin", "m": "München",
	"k": "Köln", "f": "Frankfurt", "s": "Stuttgart", "d": "Düsseldorf",
	"h": "Hannover", "do": "Dortmund", "e": "Essen", "n": "Nürnberg",
	"l": "Leipzig", "dd": "Dresden",
}

var (
	pricePattern     = regexp.MustCompile(`(?i)(?:unter|bis|max(?:imal)?\.?\s*(?:preis)?|<)\s*(\d[\d.]*)(?:\s*€|\s*euro|\s*eur)`)
	minPricePattern  = regexp.MustCompile(`(?i)(?:ab|über|von|min(?:destens)?\.?\s*(?:preis)?|>)\s*(\d[\d.]*)(?:\s*€|\s*euro|\s*eur)`)
	priceFallback    = regexp.MustCompile(`(?i)(?:unter|bis|max(?:imal)?\.?\s*(?:preis)?)\s*(\d{5,})(?:\s|$)`)
	minPriceFallback = regexp.MustCompile(`(?i)(?:ab|über|von)\s*(\d{5,})(?:\s*€|\s*euro|\s*eur|\s|$)`)
	mileagePattern   = regexp.MustCompile(`(?i)(?:max(?:imal)?\.?|bis|unter|<)\s*(\d[\d.]*)(?:\s*km|\s*kilometer)`)
	yearFromPattern  = regexp.MustCompile(`(?i)(?:ab|seit|von|min(?:destens)?\.?\s*(?:bj|baujahr)?)\s*((?:19|20)\d{2})(?:\s|$)`)
	yearToPattern    = regexp.MustCompile(`(?i)(?:bis|max(?:imal)?\.?\s*(?:bj|baujahr)?)\s*((?:19|20)\d{2})(?:\s|$)`)
	hpPattern        = regexp.MustCompile(`(?i)(?:ab|min(?:destens)?\.?)?\s*(\d+)\s*(?:ps|hp|pferde)`)
	yearOnly         = regexp.MustCompile(`\b((?:19|20)\d{2})\b`)
)

// Parse extracts search filters from a German natural language query.
// The parser is intentionally rule-based for transparency and testability.
func Parse(query string) model.SearchFilters {
	filters := model.SearchFilters{
		Query: query,
	}

	q := strings.TrimSpace(query)
	qLower := strings.ToLower(q)

	// --- Fuel type ---
	switch {
	case containsAny(qLower, "diesel"):
		filters.FuelType = model.FuelDiesel
	case containsAny(qLower, "benzin", "benziner", "otto"):
		filters.FuelType = model.FuelBenzin
	case containsAny(qLower, "elektro", "electric", "ev", "bev", "e-auto"):
		filters.FuelType = model.FuelElektro
	case containsAny(qLower, "hybrid", "phev", "plug-in"):
		filters.FuelType = model.FuelHybrid
	case containsAny(qLower, "lpg", "autogas"):
		filters.FuelType = model.FuelLPG
	case containsAny(qLower, "cng", "erdgas"):
		filters.FuelType = model.FuelCNG
	}

	// --- Transmission ---
	switch {
	case containsAny(qLower, "automatik", "automatic", "dsg", "dkt", "tiptronic", "steptronic"):
		filters.Transmission = model.TransAutomatic
	case containsAny(qLower, "schaltgetriebe", "schalter", "schaltung", "manuell", "manual"):
		filters.Transmission = model.TransManual
	}

	// --- Price (require € indicator, or fallback to 5+ digit numbers) ---
	if m := pricePattern.FindStringSubmatch(q); len(m) > 1 {
		filters.MaxPrice = parseNumber(m[1])
	} else if m := priceFallback.FindStringSubmatch(q); len(m) > 1 {
		filters.MaxPrice = parseNumber(m[1])
	}
	if m := minPricePattern.FindStringSubmatch(q); len(m) > 1 {
		filters.MinPrice = parseNumber(m[1])
	} else if m := minPriceFallback.FindStringSubmatch(q); len(m) > 1 {
		filters.MinPrice = parseNumber(m[1])
	}

	// --- Mileage ---
	if m := mileagePattern.FindStringSubmatch(q); len(m) > 1 {
		filters.MaxMileage = parseNumber(m[1])
	}

	// --- Year ---
	if m := yearFromPattern.FindStringSubmatch(q); len(m) > 1 {
		filters.MinYear, _ = strconv.Atoi(m[1])
	}
	if m := yearToPattern.FindStringSubmatch(q); len(m) > 1 {
		filters.MaxYear, _ = strconv.Atoi(m[1])
	}
	// If there's a standalone year and no year filter yet, treat as min year
	if filters.MinYear == 0 && filters.MaxYear == 0 {
		if m := yearOnly.FindString(q); m != "" {
			y, _ := strconv.Atoi(m)
			if y >= 1990 && y <= 2030 {
				filters.MinYear = y
			}
		}
	}

	// --- Horsepower ---
	if m := hpPattern.FindStringSubmatch(q); len(m) > 1 {
		hp, _ := strconv.Atoi(m[1])
		if hp > 0 {
			filters.MinHP = hp
		}
	}

	// --- Brand (longest match first) ---
	tokens := tokenize(qLower)
	for i := range tokens {
		// Try two-word brands first ("land rover")
		if i+1 < len(tokens) {
			twoWord := tokens[i] + " " + tokens[i+1]
			if brand, ok := knownBrands[twoWord]; ok {
				filters.Brand = brand
				break
			}
		}
		if brand, ok := knownBrands[tokens[i]]; ok {
			filters.Brand = brand
			break
		}
	}

	// --- Model ---
	for i := range tokens {
		if i+1 < len(tokens) {
			twoWord := tokens[i] + " " + tokens[i+1]
			if mdl, ok := knownModels[twoWord]; ok {
				filters.Model = mdl
				break
			}
		}
		if mdl, ok := knownModels[tokens[i]]; ok {
			filters.Model = mdl
			break
		}
	}

	// --- Location ---
	for _, token := range tokens {
		if city, ok := cityAliases[token]; ok {
			filters.Location = city
			break
		}
	}
	// Also check for city names directly in common German cities
	cities := []string{
		"hamburg", "berlin", "münchen", "köln", "frankfurt", "stuttgart",
		"düsseldorf", "dortmund", "essen", "bremen", "hannover", "nürnberg",
		"leipzig", "dresden", "wolfsburg", "kiel", "lübeck", "rostock",
	}
	if filters.Location == "" {
		for _, city := range cities {
			if strings.Contains(qLower, city) {
				filters.Location = capitalize(city)
				break
			}
		}
	}

	return filters
}

func parseNumber(s string) int {
	s = strings.ReplaceAll(s, ".", "")
	s = strings.ReplaceAll(s, ",", "")
	s = strings.TrimSpace(s)
	v, _ := strconv.Atoi(s)
	return v
}

func tokenize(s string) []string {
	// Remove common punctuation and split
	s = strings.NewReplacer(
		",", " ", ";", " ", ":", " ",
		"(", " ", ")", " ",
		"€", " ", "\"", " ",
	).Replace(s)
	fields := strings.Fields(s)

	// Also add hyphenated parts as separate tokens
	var result []string
	for _, f := range fields {
		result = append(result, f)
		if strings.Contains(f, "-") {
			result = append(result, strings.Split(f, "-")...)
		}
	}
	return result
}

func containsAny(s string, keywords ...string) bool {
	for _, kw := range keywords {
		if strings.Contains(s, kw) {
			return true
		}
	}
	return false
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	r := []rune(s)
	return strings.ToUpper(string(r[0])) + string(r[1:])
}
