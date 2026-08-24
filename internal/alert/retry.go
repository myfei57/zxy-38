package alert

import (
	"fmt"
	"path/filepath"
	"time"

	"coldchain/internal/store"
	"coldchain/internal/temp"
)

// RetryState tracks dispatch attempts of one alert.
type RetryState struct {
	AlertID  string    `json:"alert_id"`
	Attempts int       `json:"attempts"`
	LastAt   time.Time `json:"last_at"`
}

// Retry dispatches alert notifications with a bounded number of attempts.
type Retry struct {
	root        *store.Root
	clock       temp.Clock
	maxAttempts int
}

// NewRetry returns a Retry dispatcher.
func NewRetry(root *store.Root, clock temp.Clock, maxAttempts int) *Retry {
	if maxAttempts <= 0 {
		maxAttempts = 3
	}
	return &Retry{root: root, clock: clock, maxAttempts: maxAttempts}
}

// Notify increments the attempt counter and returns the new attempt number.
func (r *Retry) Notify(alertID string) (int, error) {
	state, err := r.Attempts(alertID)
	if err != nil {
		return 0, err
	}
	if state.Attempts >= r.maxAttempts {
		return 0, fmt.Errorf("alert: %s exhausted %d attempts", alertID, r.maxAttempts)
	}
	state.Attempts++
	state.LastAt = r.clock.Now()
	if err := r.root.WriteJSON(filepath.Join("retry", alertID+".json"), state); err != nil {
		return 0, err
	}
	return state.Attempts, nil
}

// Attempts returns the current retry state of an alert.
func (r *Retry) Attempts(alertID string) (RetryState, error) {
	var state RetryState
	if err := r.root.ReadJSON(filepath.Join("retry", alertID+".json"), &state); err != nil {
		if store.IsNotFound(err) {
			return RetryState{AlertID: alertID}, nil
		}
		return RetryState{}, err
	}
	return state, nil
}

// MaxAttempts returns the configured cap.
func (r *Retry) MaxAttempts() int {
	return r.maxAttempts
}
