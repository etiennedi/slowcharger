// internal/loop/runner.go
package loop

import (
	"context"
	"time"

	// "yourmodule/internal/domain"
	"github.com/etiennedi/slowcharger/internal/domain"
	"github.com/etiennedi/slowcharger/internal/ports"
)

type Runner struct {
	Interval     time.Duration
	ConfigLoader ports.ConfigLoader
	Controller   *domain.Controller
	Reader       ports.BatteryStateReader
	Writer       ports.ESSMinSoCWriter
	Log          ports.Logger
}

func (r *Runner) Start(ctx context.Context) error {
	ticker := time.NewTicker(r.Interval)
	defer ticker.Stop()

	// Run once immediately at startup
	if err := r.tick(ctx); err != nil {
		r.Log.Error("tick error", "err", err)
	}

	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-ticker.C:
			if err := r.tick(ctx); err != nil {
				r.Log.Error("tick error", "err", err)
			}
		}
	}
}

func (r *Runner) tick(ctx context.Context) error {
	r.Log.Info("tick")

	// Reload config each tick to pick up changes
	cfg, err := r.ConfigLoader.Load()
	if err != nil {
		r.Log.Error("failed to load config", "err", err)
		return err
	}

	// Check if control is active
	if !cfg.Active {
		r.Log.Info("control inactive, skipping tick")
		return nil
	}

	// Update controller with potentially new config values
	r.Controller.DesiredMinSoC = cfg.DesiredMinSoC

	actual, currentMin, err := r.Reader.ReadState(ctx)
	if err != nil {
		r.Log.Error("failed to read state", "err", err)
		return err
	}

	st := domain.State{
		ActualSoC:     actual,
		CurrentMinSoC: currentMin,
	}

	decision := r.Controller.Decide(st)

	r.Log.Info("decision",
		"actual_soc", st.ActualSoC,
		"current_min_soc", st.CurrentMinSoC,
		"desired_min_soc", r.Controller.DesiredMinSoC,
		"should_update", decision.ShouldUpdate,
		"reason", decision.Reason,
	)

	if decision.ShouldUpdate {
		if err := r.Writer.SetMinSoC(ctx, decision.NewMinSoC); err != nil {
			r.Log.Error("failed to update min soc", "err", err, "new_min_soc", decision.NewMinSoC)
			return err
		}
		r.Log.Info("min soc updated", "new_min_soc", decision.NewMinSoC)
	}

	return nil
}
