package agent

import (
	"fmt"
	"math"
	"strings"
	"time"

	"github.com/hmad28/ctrlztechleague/backend/internal/models"
)

// CalculateFee menghitung biaya tambahan secara deterministik di Go berdasarkan Rate Card proyek.
func CalculateFee(
	contractValue int64,
	pricingMode string,
	rules models.RateRules,
	hourlyFallback int64,
	tier string,
	estimatedHours float64,
) (int64, string) {
	if estimatedHours <= 0 {
		estimatedHours = 2
	}
	tier = normalizeTier(tier)

	switch pricingMode {
	case models.PricingComplexityFlat:
		var flat int64
		switch tier {
		case models.TierMinor:
			flat = rules.MinorFlat
			if flat <= 0 {
				flat = 150000
			}
		case models.TierMajor:
			flat = rules.MajorFlat
			if flat <= 0 {
				flat = 750000
			}
		default:
			flat = rules.ModerateFlat
			if flat <= 0 {
				flat = 350000
			}
		}
		return flat, fmt.Sprintf("Tarif tetap bobot %s = %s", tierLabelID(tier), FormatIDR(flat))

	case models.PricingEffortRate:
		rate := rules.HourlyRate
		if rate <= 0 {
			rate = hourlyFallback
		}
		if rate <= 0 && rules.DailyRate > 0 {
			days := math.Ceil(estimatedHours / 6.0)
			if days < 1 {
				days = 1
			}
			fee := int64(days) * rules.DailyRate
			return fee, fmt.Sprintf("%.0f hari x %s/hari = %s", days, FormatIDR(rules.DailyRate), FormatIDR(fee))
		}
		if rate <= 0 {
			rate = 150000
		}
		fee := int64(math.Round(estimatedHours * float64(rate)))
		return fee, fmt.Sprintf("%.1f jam x %s/jam = %s", estimatedHours, FormatIDR(rate), FormatIDR(fee))

	default: // complexity_percent
		var pct float64
		switch tier {
		case models.TierMinor:
			pct = rules.MinorPct
			if pct <= 0 {
				pct = 10
			}
		case models.TierMajor:
			pct = rules.MajorPct
			if pct <= 0 {
				pct = 40
			}
		default:
			pct = rules.ModeratePct
			if pct <= 0 {
				pct = 20
			}
		}
		if contractValue > 0 {
			fee := int64(math.Round(float64(contractValue) * pct / 100.0))
			return fee, fmt.Sprintf("Bobot %s (%.0f%% x %s) = %s", tierLabelID(tier), pct, FormatIDR(contractValue), FormatIDR(fee))
		}
		rate := rules.HourlyRate
		if rate <= 0 {
			rate = hourlyFallback
		}
		if rate <= 0 {
			rate = 150000
		}
		fee := int64(math.Round(estimatedHours * float64(rate)))
		return fee, fmt.Sprintf("%.1f jam x %s/jam = %s", estimatedHours, FormatIDR(rate), FormatIDR(fee))
	}
}

// SuggestDeadline menghitung usulan deadline baru dengan menghindari slot kalender yang penuh.
func SuggestDeadline(initialDeadline *string, estimatedHours float64, busySlots []models.BusySlot, now time.Time) (string, int, []models.BusySlot) {
	base := now.Truncate(24 * time.Hour)
	if initialDeadline != nil && strings.TrimSpace(*initialDeadline) != "" {
		if parsed, err := time.Parse("2006-01-02", strings.TrimSpace(*initialDeadline)); err == nil {
			if parsed.After(base) {
				base = parsed
			}
		}
	}

	busyMap := make(map[string]models.BusySlot, len(busySlots))
	for _, s := range busySlots {
		if s.HoursBusy >= 6 {
			busyMap[s.Date] = s
		}
	}

	workDaysNeeded := int(math.Ceil(estimatedHours / 6.0))
	if workDaysNeeded < 1 {
		workDaysNeeded = 1
	}

	cursor := base
	var collided []models.BusySlot
	allocated := 0
	for allocated < workDaysNeeded {
		cursor = cursor.AddDate(0, 0, 1)
		dateStr := cursor.Format("2006-01-02")
		if slot, busy := busyMap[dateStr]; busy {
			collided = append(collided, slot)
			continue
		}
		allocated++
	}

	delayDays := int(cursor.Sub(base).Hours() / 24)
	if delayDays < 1 {
		delayDays = 1
	}
	return cursor.Format("2006-01-02"), delayDays, collided
}

// DraftMessagesByTone menghasilkan draf pesan bahasa Indonesia yang sopan dan natural sesuai nada pilihan freelancer.
func DraftMessagesByTone(p models.Project, summary string, fee int64, newDeadline, classification string) map[string]string {
	client := p.ClientName
	if client == "" {
		client = "Kak"
	}
	feeStr := FormatIDR(fee)
	deadlinePart := ""
	if newDeadline != "" {
		deadlinePart = fmt.Sprintf(" dan penyesuaian estimasi selesai ke %s", newDeadline)
	}

	warm := fmt.Sprintf(
		"Halo %s, terima kasih banyak masukannya! Untuk permintaan tambahan (%s), karena sudah melewati kesepakatan awal (%dx revisi), saya buatkan rincian penyesuaiannya ya sebesar %s%s. Kalau sudah cocok, tinggal klik Setuju di link ini supaya langsung saya kerjakan. Terima kasih banyak!",
		client, summary, p.RevisionQuota, feeStr, deadlinePart,
	)

	neutral := fmt.Sprintf(
		"Halo %s, menindaklanjuti permintaan tambahan (%s), item ini berada di luar cakupan kesepakatan awal (%s). Estimasi biaya tambahannya adalah %s%s. Silakan tinjau dan konfirmasi persetujuannya melalui tautan Change Order berikut sebelum pengerjaan dimulai.",
		client, summary, p.Title, feeStr, deadlinePart,
	)

	firm := fmt.Sprintf(
		"Halo %s, sesuai kesepakatan awal proyek %s (kuota %dx revisi sudah terpenuhi), permintaan tambahan (%s) memerlukan Change Order terpisah dengan biaya %s%s. Pengerjaan tambahan akan saya mulai setelah dokumen Change Order pada tautan berikut disetujui.",
		client, p.Title, p.RevisionQuota, summary, feeStr, deadlinePart,
	)

	goodwill := fmt.Sprintf(
		"Halo %s, untuk permintaan kali ini (%s) sebenarnya sudah di luar batas kesepakatan awal proyek %s. Namun sebagai bentuk apresiasi kerja sama kita, bagian ini saya bantu gratiskan khusus kali ini ya. Untuk tambahan berikutnya nanti kita sesuaikan via Change Order.",
		client, summary, p.Title,
	)

	clarify := fmt.Sprintf(
		"Halo %s, supaya tidak salah pengerjaan terkait permintaan \"%s\", boleh dibantu konfirmasi detail yang diinginkan dan apakah ini masuk ke tambahan fitur/revisi di luar kesepakatan awal (%dx revisi)? Terima kasih!",
		client, summary, p.RevisionQuota,
	)

	if classification == models.ClassGrayArea {
		warm = clarify
	}

	return map[string]string{
		"warm":     warm,
		"neutral":  neutral,
		"firm":     firm,
		"goodwill": goodwill,
		"clarify":  clarify,
	}
}

func FormatIDR(amount int64) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	s := fmt.Sprintf("%d", amount)
	var parts []string
	for len(s) > 3 {
		parts = append([]string{s[len(s)-3:]}, parts...)
		s = s[:len(s)-3]
	}
	parts = append([]string{s}, parts...)
	out := "Rp " + strings.Join(parts, ".")
	if neg {
		return "-" + out
	}
	return out
}

func normalizeTier(t string) string {
	switch strings.ToLower(strings.TrimSpace(t)) {
	case models.TierMinor, "ringan", "low":
		return models.TierMinor
	case models.TierMajor, "berat", "high":
		return models.TierMajor
	default:
		return models.TierModerate
	}
}

func tierLabelID(t string) string {
	switch normalizeTier(t) {
	case models.TierMinor:
		return "Ringan"
	case models.TierMajor:
		return "Berat"
	default:
		return "Sedang"
	}
}
