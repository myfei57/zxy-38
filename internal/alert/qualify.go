package alert

import (
	"fmt"

	"coldchain/internal/temp"
)

// TempOK qualifies one reading against a cargo temperature band. It is the
// single gate the handover confirmation must pass before signing.
func TempOK(r temp.Reading, min, max float64) (bool, string) {
	if r.Temp > max {
		return false, fmt.Sprintf("reading %.2f exceeds max %.2f", r.Temp, max)
	}
	if r.Temp < min {
		return false, fmt.Sprintf("reading %.2f below min %.2f", r.Temp, min)
	}
	return true, "temperature OK"
}

// Qualify is the verdict used by the console dashboard.
func Qualify(r temp.Reading, min, max float64) string {
	ok, reason := TempOK(r, min, max)
	if ok {
		return "pass"
	}
	return "fail: " + reason
}
