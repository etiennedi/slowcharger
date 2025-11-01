package ports

import (
	"context"

	"github.com/etiennedi/slowcharger/internal/config"
)

type BatteryStateReader interface {
	// Reads the actual SoC and the ESS's configured min SoC
	ReadState(ctx context.Context) (actualSoC float64, currentMinSoC float64, err error)
}

type ESSMinSoCWriter interface {
	// Sets the ESS min SoC (in %) on the device/controller.
	SetMinSoC(ctx context.Context, soc float64) error
}

type Logger interface {
	Info(msg string, kv ...any)
	Warn(msg string, kv ...any)
	Error(msg string, kv ...any)
}

type ConfigLoader interface {
	// Loads the current configuration
	Load() (*config.Config, error)
}
