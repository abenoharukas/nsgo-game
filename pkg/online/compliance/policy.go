// Package compliance contains provider-neutral policy checks for mainland China online-game flows.
// Identity verification and authoritative login/logout reporting remain server integrations.
package compliance

import "time"

type Tier uint8

const (
	TierUnknown Tier = iota
	TierAdult
	TierMinorUnder8
	TierMinor8To15
	TierMinor16To17
)

type Limits struct {
	MaxPaymentCNY int64
	MaxMonthlyCNY int64
}

// LimitsForAge returns the statutory spending limits for a verified age. Unknown or negative ages are refused.
func LimitsForAge(age int) (Limits, bool) {
	switch {
	case age < 0:
		return Limits{}, false
	case age < 8:
		return Limits{0, 0}, true
	case age < 16:
		return Limits{50, 200}, true
	case age < 18:
		return Limits{100, 400}, true
	default:
		return Limits{}, true
	}
}

// TierForAge maps a verified age to the policy tier. Unknown ages are TierUnknown.
func TierForAge(age int) Tier {
	if age < 0 {
		return TierUnknown
	}
	switch {
	case age < 8:
		return TierMinorUnder8
	case age < 16:
		return TierMinor8To15
	case age < 18:
		return TierMinor16To17
	default:
		return TierAdult
	}
}

// MinorPlayWindow reports whether a minor may play at now. The statutory window is 20:00–21:00 Beijing time on Friday, Saturday, Sunday and public holidays. holidays contains Beijing calendar dates.
func MinorPlayWindow(now time.Time, holidays map[string]bool) bool {
	loc, err := time.LoadLocation("Asia/Shanghai")
	if err != nil {
		return false
	}
	local := now.In(loc)
	weekday := local.Weekday()
	if weekday != time.Friday && weekday != time.Saturday && weekday != time.Sunday {
		if holidays == nil || !holidays[local.Format("2006-01-02")] {
			return false
		}
	}
	minutes := local.Hour()*60 + local.Minute()
	return minutes >= 20*60 && minutes < 21*60
}

// PaymentAllowed checks one payment against the per-payment and monthly totals for a verified age.
func PaymentAllowed(age int, paymentCNY, monthTotalCNY int64) bool {
	limits, ok := LimitsForAge(age)
	if !ok || paymentCNY < 0 || monthTotalCNY < 0 {
		return false
	}
	return paymentCNY <= limits.MaxPaymentCNY && monthTotalCNY <= limits.MaxMonthlyCNY && paymentCNY <= limits.MaxMonthlyCNY-monthTotalCNY
}
