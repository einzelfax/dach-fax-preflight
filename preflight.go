package dachfax

import (
	"fmt"
	"strings"
	"unicode"
)

// ValidationResult describes the DACH landline & Sonderrufnummern preflight outcome.
type ValidationResult struct {
	Valid       bool   `json:"valid"`
	Country     string `json:"country"`
	E164        string `json:"e164,omitempty"`
	AreaCode    string `json:"area_code,omitempty"`
	CityHint    string `json:"city_hint,omitempty"`
	BlockedRule string `json:"blocked_rule,omitempty"`
	Reason      string `json:"reason"`
}

// Group3Spec describes ITU-T Group 3 Fine mode geometry for DIN A4 pages.
type Group3Spec struct {
	Pages           int     `json:"pages"`
	HorizontalDPI   int     `json:"horizontal_dpi"`
	VerticalDPI     int     `json:"vertical_dpi"`
	WidthPx         int     `json:"width_px"`
	HeightPx        int     `json:"height_px"`
	EstSeconds14k4  int     `json:"est_seconds_14k4"`
	RecommendedPack string  `json:"recommended_pack"`
	PriceEUR        float64 `json:"price_eur"`
}

// SendeberichtRequirement models the fields of a German qualifizierter Sendebericht.
type SendeberichtRequirement struct {
	Field     string `json:"field"`
	Mandatory bool   `json:"mandatory"`
	Note      string `json:"note"`
}

var germanMajorCities = map[string]string{
	"30":  "Berlin",
	"40":  "Hamburg",
	"69":  "Frankfurt am Main",
	"89":  "Muenchen",
	"211": "Duesseldorf",
	"221": "Koeln",
	"228": "Bonn",
	"231": "Dortmund",
	"341": "Leipzig",
	"351": "Dresden",
	"421": "Bremen",
	"511": "Hannover",
	"711": "Stuttgart",
	"911": "Nuernberg",
}

var austrianMajorCities = map[string]string{
	"1":   "Wien",
	"316": "Graz",
	"512": "Innsbruck",
	"662": "Salzburg",
	"732": "Linz",
}

var swissMajorCities = map[string]string{
	"21": "Lausanne",
	"22": "Genf",
	"31": "Bern",
	"44": "Zuerich",
	"61": "Basel",
}

// NormalizeDigits strips formatting punctuation while preserving a leading '+'.
func NormalizeDigits(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "00") {
		s = "+" + s[2:]
	}
	var b strings.Builder
	for i, r := range s {
		if r == '+' && i == 0 {
			b.WriteRune(r)
		} else if unicode.IsDigit(r) {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ValidateDACHNumber validates +49 (DE), +43 (AT), and +41 (CH) geographic landline
// fax numbers and blocks Sonderrufnummern, mobile, and emergency ranges.
func ValidateDACHNumber(raw string) ValidationResult {
	norm := NormalizeDigits(raw)
	if norm == "" {
		return ValidationResult{Valid: false, Reason: "Leere Rufnummer."}
	}

	// Default national German dialing starting with single 0 -> +49
	if strings.HasPrefix(norm, "0") && !strings.HasPrefix(norm, "00") {
		norm = "+49" + norm[1:]
	}

	var country, national string
	switch {
	case strings.HasPrefix(norm, "+49"):
		country = "DE"
		national = norm[3:]
	case strings.HasPrefix(norm, "+43"):
		country = "AT"
		national = norm[3:]
	case strings.HasPrefix(norm, "+41"):
		country = "CH"
		national = norm[3:]
	default:
		return ValidationResult{
			Valid:       false,
			BlockedRule: "non_dach",
			Reason:      "Nur Festnetz-Faxnummern in Deutschland (+49), Oesterreich (+43) und der Schweiz (+41) werden unterstuetzt.",
		}
	}

	if len(national) < 6 || len(national) > 13 {
		return ValidationResult{
			Valid:       false,
			Country:     country,
			BlockedRule: "invalid_length",
			Reason:      fmt.Sprintf("Ungueltige Rufnummernlaenge (%d Ziffern nach Landesvorwahl).", len(national)),
		}
	}

	switch country {
	case "DE":
		for _, bad := range []string{"110", "112", "115", "116", "137", "180", "190", "32", "700", "800", "900", "15", "16", "17"} {
			if strings.HasPrefix(national, bad) {
				return ValidationResult{
					Valid:       false,
					Country:     "DE",
					BlockedRule: "0" + bad,
					Reason:      fmt.Sprintf("Sonder-, Mobilfunk- oder Notrufnummer (0%s...) ist fuer den Online-Faxversand gesperrt.", bad),
				}
			}
		}
		area, city := matchPrefix(national, germanMajorCities)
		return ValidationResult{
			Valid:    true,
			Country:  "DE",
			E164:     "+49" + national,
			AreaCode: area,
			CityHint: city,
			Reason:   "Gueltige deutsche Festnetz-Faxnummer.",
		}
	case "AT":
		for _, bad := range []string{"112", "122", "133", "144", "650", "660", "664", "670", "676", "680", "681", "688", "699", "800", "810", "820", "900", "901", "930", "931"} {
			if strings.HasPrefix(national, bad) {
				return ValidationResult{
					Valid:       false,
					Country:     "AT",
					BlockedRule: "0" + bad,
					Reason:      fmt.Sprintf("Oesterreichische Sonder- oder Mobilfunknummer (0%s...) ist gesperrt.", bad),
				}
			}
		}
		area, city := matchPrefix(national, austrianMajorCities)
		return ValidationResult{
			Valid:    true,
			Country:  "AT",
			E164:     "+43" + national,
			AreaCode: area,
			CityHint: city,
			Reason:   "Gueltige oesterreichische Festnetz-Faxnummer.",
		}
	case "CH":
		for _, bad := range []string{"112", "117", "118", "144", "74", "75", "76", "77", "78", "79", "800", "840", "842", "844", "848", "900", "901", "906"} {
			if strings.HasPrefix(national, bad) {
				return ValidationResult{
					Valid:       false,
					Country:     "CH",
					BlockedRule: "0" + bad,
					Reason:      fmt.Sprintf("Schweizer Sonder- oder Mobilfunknummer (0%s...) ist gesperrt.", bad),
				}
			}
		}
		area, city := matchPrefix(national, swissMajorCities)
		return ValidationResult{
			Valid:    true,
			Country:  "CH",
			E164:     "+41" + national,
			AreaCode: area,
			CityHint: city,
			Reason:   "Gueltige schweizerische Festnetz-Faxnummer.",
		}
	}
	return ValidationResult{Valid: false, Reason: "Unbekannter Fehler."}
}

func matchPrefix(national string, table map[string]string) (string, string) {
	for _, length := range []int{3, 2, 1} {
		if len(national) >= length {
			p := national[:length]
			if city, ok := table[p]; ok {
				return "0" + p, city
			}
		}
	}
	return "", ""
}

// EstimateGroup3PageBudget returns ITU-T Group 3 Fine DIN A4 specs and pack pricing.
func EstimateGroup3PageBudget(pages int) Group3Spec {
	if pages < 1 {
		pages = 1
	}
	pack := "Einzel-Fax (1-5 Seiten)"
	price := 2.99
	if pages > 5 && pages <= 15 {
		pack = "3er-Paket (bis 15 Seiten / 3 Faxe)"
		price = 7.99
	} else if pages > 15 {
		pack = "Buero-Paket (bis 50 Seiten / 10 Faxe)"
		price = 19.99
	}
	return Group3Spec{
		Pages:           pages,
		HorizontalDPI:   204,
		VerticalDPI:     196,
		WidthPx:         1728,
		HeightPx:        2292,
		EstSeconds14k4:  pages * 28,
		RecommendedPack: pack,
		PriceEUR:        price,
	}
}

// BuildQualifizierterSendeberichtChecklist returns BGH-aligned Sendebericht criteria.
func BuildQualifizierterSendeberichtChecklist() []SendeberichtRequirement {
	return []SendeberichtRequirement{
		{Field: "Empfaenger-Faxnummer (E.164)", Mandatory: true, Note: "Vollstaendige Zielnummer inkl. +49/+43/+41"},
		{Field: "Uebertragungsstatus OK", Mandatory: true, Note: "Indizwirkung fuer Zugang nach BGH IX ZR 148/10"},
		{Field: "Miniaturvorschau Seite 1", Mandatory: true, Note: "Verkleinerte Abbildung der ersten uebertragenen Seite (qualifizierter Sendebericht)"},
		{Field: "Zeitstempel (CET/UTC) & Seitenzahl", Mandatory: true, Note: "Belegt fristwahrende Uebermittlung vor Fristablauf"},
		{Field: "DSGVO 24h-Loeschung (store_media=false)", Mandatory: true, Note: "Keine dauerhafte Dokumentenspeicherung beim Carrier"},
	}
}
