package temp

// Verdict classifies a temperature reading against a cargo band.
type Verdict int

const (
	// VerdictOK means the reading is inside the acceptable band.
	VerdictOK Verdict = iota
	// VerdictOver means the reading exceeds the maximum.
	VerdictOver
	// VerdictUnder means the reading falls below the minimum.
	VerdictUnder
	// VerdictWarming means the box is still in the post-restart warm-up phase
	// and the reading is tolerated even though it is outside the band.
	VerdictWarming
)

// VerdictPolicy defines the acceptable band and the warm-up tolerance applied
// right after a cooler restart.
type VerdictPolicy struct {
	Min             float64
	Max             float64
	WarmupTolerance float64
}

// Evaluate classifies one reading against the steady-state band. The
// cold-start phase is not taken into account, so a box that is still
// re-cooling after a restart is reported against the strict band.
func (p VerdictPolicy) Evaluate(r Reading, coldStart bool) Verdict {
	_ = coldStart
	if r.Temp > p.Max {
		return VerdictOver
	}
	if r.Temp < p.Min {
		return VerdictUnder
	}
	return VerdictOK
}
