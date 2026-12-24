package store

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

// CalculateFee computes additional fee deterministically from the project's rate card rules.
// The LLM never invents the final Rupiah value.
func CalculateFee(contractValue int64, pricingMode string, rules models.RateRules, tier string, estimatedHours float64) (int64, string) {
	tier = strings.ToLower(strings.TrimSpace(tier))
	if tier != "minor" && tier != "moderate" && tier != "major" {
		tier = "moderate"
	}

	switch pricingMode {
	case "complexity_flat":
		switch tier {
		case "minor":
			fee := rules.MinorFlat
			if fee <= 0 {
				fee = 250000
			}
			return fee, fmt.Sprintf("Tarif Tetap Ringan = %s", FormatRupiah(fee))
		case "major":
			fee := rules.MajorFlat
			if fee <= 0 {
				fee = 1000000
			}
			return fee, fmt.Sprintf("Tarif Tetap Berat = %s", FormatRupiah(fee))
		default:
			fee := rules.ModerateFlat
			if fee <= 0 {
				fee = 500000
			}
			return fee, fmt.Sprintf("Tarif Tetap Sedang = %s", FormatRupiah(fee))
		}

	case "effort_rate":
		rate := rules.HourlyRate
		if rate <= 0 {
			rate = 100000
		}
		hours := estimatedHours
		if hours <= 0 {
			hours = 4
		}
		fee := int64(math.Round(hours*float64(rate)/10000.0)) * 10000
		return fee, fmt.Sprintf("%.1f jam × %s/jam = %s", hours, FormatRupiah(rate), FormatRupiah(fee))

	default: // complexity_percent (default Indonesia)
		pct := rules.ModeratePct
		label := "Sedang"
		switch tier {
		case "minor":
			pct = rules.MinorPct
			label = "Ringan"
			if pct <= 0 {
				pct = 10
			}
		case "major":
			pct = rules.MajorPct
			label = "Berat"
			if pct <= 0 {
				pct = 40
			}
		default:
			if pct <= 0 {
				pct = 20
			}
		}
		fee := int64(math.Round((float64(contractValue)*pct/100.0)/10000.0)) * 10000
		return fee, fmt.Sprintf("Bobot %s (%.0f%% × %s) = %s", label, pct, FormatRupiah(contractValue), FormatRupiah(fee))
	}
}

func TierLabelID(tier string) string {
	switch strings.ToLower(tier) {
	case "minor":
		return "Ringan"
	case "major":
		return "Berat"
	default:
		return "Sedang"
	}
}

func FormatRupiah(n int64) string {
	if n < 0 {
		return "-" + FormatRupiah(-n)
	}
	s := fmt.Sprintf("%d", n)
	var b strings.Builder
	b.WriteString("Rp")
	l := len(s)
	for i, ch := range s {
		if i > 0 && (l-i)%3 == 0 {
			b.WriteByte('.')
		}
		b.WriteRune(ch)
	}
	return b.String()
}

var indonesianMonthsShort = [...]string{
	"", "Jan", "Feb", "Mar", "Apr", "Mei", "Jun", "Jul", "Agu", "Sep", "Okt", "Nov", "Des",
}

func FormatDateIDShort(ymd string) string {
	t, err := time.Parse("2006-01-02", ymd)
	if err != nil {
		return ymd
	}
	return fmt.Sprintf("%d %s %d", t.Day(), indonesianMonthsShort[int(t.Month())], t.Year())
}

func DaysBetween(fromYMD, toYMD string) int {
	from, err1 := time.Parse("2006-01-02", fromYMD)
	to, err2 := time.Parse("2006-01-02", toYMD)
	if err1 != nil || err2 != nil {
		return 0
	}
	diff := int(math.Round(to.Sub(from).Hours() / 24.0))
	if diff < 0 {
		return 0
	}
	return diff
}
