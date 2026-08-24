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

// Evaluate classifies one reading. During the cold-start phase the tolerance
// is widened, so a box that is legitimately re-cooling after a restart is not
// reported as over-temperature.
func (p VerdictPolicy) Evaluate(r Reading, coldStart bool) Verdict {
	if coldStart && p.WarmupTolerance > 0 {
		if r.Temp > p.Max+p.WarmupTolerance {
			return VerdictOver
		}
		if r.Temp < p.Min-p.WarmupTolerance {
			return VerdictUnder
		}
		if r.Temp > p.Max || r.Temp < p.Min {
			return VerdictWarming
		}
		return VerdictOK
	}
	if r.Temp > p.Max {
		return VerdictOver
	}
	if r.Temp < p.Min {
		return VerdictUnder
	}
	return VerdictOK
}
