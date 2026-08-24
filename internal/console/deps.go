package console

import (
	"coldchain/internal/alert"
	"coldchain/internal/audit"
	"coldchain/internal/cargo"
	"coldchain/internal/cooler"
	"coldchain/internal/handover"
	"coldchain/internal/ns"
	"coldchain/internal/quota"
	"coldchain/internal/store"
	"coldchain/internal/task"
	"coldchain/internal/temp"
	"coldchain/internal/vehicle"
)

// Deps bundles every service the console exposes.
type Deps struct {
	Root        *store.Root
	Clock       temp.Clock
	Namespaces  *ns.Registry
	Vehicles    *vehicle.Service
	Cargo       *cargo.Service
	Series      *temp.Series
	Sampler     *temp.Sampler
	Quota       *quota.Service
	Tasks       *task.Service
	Checkpoints *task.CheckpointService
	Cooler      *cooler.Service
	Alerts      *alert.Service
	Retry       *alert.Retry
	Handover    *handover.Confirmer
	Audit       *audit.Service
	Defrost     *cooler.DefrostPlanner
	Duty        *cooler.DutyController
	Restart     *cooler.RestartTracker
	GapFiller   *temp.GapFiller
	Epochs      *temp.EpochManager
	Logs        *store.LogStore

	// VerdictPolicy is the steady-state band used by the sample pipeline.
	VerdictPolicy temp.VerdictPolicy
}
