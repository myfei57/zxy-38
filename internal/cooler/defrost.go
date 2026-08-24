package cooler

import (
	"time"

	"coldchain/internal/temp"
)

// DefrostPolicy defines the defrost cadence of a cooler.
type DefrostPolicy struct {
	Duration time.Duration
	Period   time.Duration
}

// Decision is the defrost scheduler verdict.
type Decision int

const (
	// DecisionIdle means no defrost is active.
	DecisionIdle Decision = iota
	// DecisionDefrost means the evaporator should defrost now.
	DecisionDefrost
)

// DefrostPlanner schedules defrost windows on the grid anchored at the live
// clock baseline. When the platform clock is recalibrated, the windows must
// realign to the new baseline instead of drifting with the old one.
type DefrostPlanner struct {
	clock    temp.Clock
	policy   DefrostPolicy
	baseline time.Time
}

// NewDefrostPlanner returns a planner anchored at the current clock baseline.
func NewDefrostPlanner(clock temp.Clock, policy DefrostPolicy) *DefrostPlanner {
	return &DefrostPlanner{
		clock:    clock,
		policy:   policy,
		baseline: clock.Baseline(),
	}
}

// Evaluate decides whether defrost must run at now. The window grid is always
// derived from the live clock baseline so a recalibration moves the windows.
func (p *DefrostPlanner) Evaluate(now time.Time) Decision {
	baseline := p.baseline
	slot := baseline
	for !slot.Add(p.policy.Duration).After(now) {
		slot = slot.Add(p.policy.Period)
	}
	if now.Before(slot) {
		return DecisionIdle
	}
	return DecisionDefrost
}
