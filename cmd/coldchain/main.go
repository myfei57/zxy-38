package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"coldchain/internal/alert"
	"coldchain/internal/audit"
	"coldchain/internal/cargo"
	"coldchain/internal/console"
	"coldchain/internal/cooler"
	"coldchain/internal/handover"
	"coldchain/internal/ns"
	"coldchain/internal/quota"
	"coldchain/internal/store"
	"coldchain/internal/task"
	"coldchain/internal/temp"
	"coldchain/internal/vehicle"
)

func main() {
	dataDir := flag.String("data", "./data", "data directory")
	addr := flag.String("addr", "127.0.0.1:8080", "listen address")
	flag.Parse()

	root := store.NewRoot(*dataDir)
	clock := temp.NewSystemClock()
	namespaces := ns.NewRegistry(root, clock)
	vehicles := vehicle.NewService(root, clock, namespaces)
	audits := audit.NewService(root, clock)
	cargos := cargo.NewService(root, clock, namespaces)
	series := temp.NewSeries(root, clock)
	quotaService := quota.NewService(root, quota.DefaultDailyLimit)
	sampler := temp.NewSampler(series, quotaService, clock)
	tasks := task.NewService(root, clock)
	checkpoints := task.NewCheckpointService(root, clock, tasks)
	alerts := alert.NewService(root, clock, 30*time.Minute, audits)
	retry := alert.NewRetry(root, clock, 3)
	coolerService := cooler.NewService(root, clock, vehicles, audits)
	confirmer := handover.NewConfirmer(root, clock, series)
	defrost := cooler.NewDefrostPlanner(clock, cooler.DefrostPolicy{Duration: 30 * time.Minute, Period: 2 * time.Hour})
	duty := cooler.NewDutyController(clock, 10*time.Minute, 6*time.Minute)
	restart := cooler.NewRestartTracker(root, clock, 5*time.Minute)
	gapFiller := temp.NewGapFiller(store.NewReadingDir(root), clock)
	logs := store.NewLogStore(root, time.Hour)
	epochs := temp.NewEpochManager(logs, clock)

	deps := console.Deps{
		Root:          root,
		Clock:         clock,
		Namespaces:    namespaces,
		Vehicles:      vehicles,
		Cargo:         cargos,
		Series:        series,
		Sampler:       sampler,
		Quota:         quotaService,
		Tasks:         tasks,
		Checkpoints:   checkpoints,
		Cooler:        coolerService,
		Alerts:        alerts,
		Retry:         retry,
		Handover:      confirmer,
		Audit:         audits,
		Defrost:       defrost,
		Duty:          duty,
		Restart:       restart,
		GapFiller:     gapFiller,
		Epochs:        epochs,
		Logs:          logs,
		VerdictPolicy: temp.VerdictPolicy{Min: 2, Max: 8, WarmupTolerance: 2},
	}

	server := console.NewServer(*addr, deps)
	if err := server.Start(); err != nil {
		log.Fatalf("coldchain: start: %v", err)
	}
	log.Printf("coldchain listening on %s (data=%s)", server.Addr(), *dataDir)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "coldchain: shutdown: %v\n", err)
		os.Exit(1)
	}
	log.Print("coldchain stopped")
}
