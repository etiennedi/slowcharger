// cmd/batteryctl/main.go
package main

import (
	"context"
	"flag"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/etiennedi/slowcharger/internal/adapters"
	"github.com/etiennedi/slowcharger/internal/config"
	"github.com/etiennedi/slowcharger/internal/domain"
	"github.com/etiennedi/slowcharger/internal/loop"

	// "yourmodule/internal/config"
	// "yourmodule/internal/domain"
	// "yourmodule/internal/loop"

	"gopkg.in/yaml.v3"
)

func main() {
	// --- 0. parse flags
	configPath := flag.String("config", "config.yaml", "path to configuration file")
	flag.Parse()

	// --- 1. load config
	cfg, err := loadConfig(*configPath)
	if err != nil {
		panic(err)
	}

	// --- 2. logger
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	logAdapter := adapters.NewSlogLogger(logger)

	// --- 3. config loader (for runtime reloading)
	configLoader := adapters.NewFileConfigLoader(*configPath)

	victron, err := adapters.NewVictronModbus(
		fmt.Sprintf("%s:%d", cfg.ModbusHost, cfg.ModbusPort),
		100,           // unit/slave ID
		2*time.Second, // timeout
	)
	if err != nil {
		panic(err)
	}

	// --- 4. controller
	ctrl := &domain.Controller{
		DesiredMinSoC: cfg.DesiredMinSoC,
	}

	// --- 5. runner
	r := &loop.Runner{
		Interval:     time.Duration(cfg.ControlIntervalSeconds) * time.Second,
		ConfigLoader: configLoader,
		Controller:   ctrl,
		Reader:       victron,
		Writer:       victron,
		Log:          logAdapter,
	}

	// --- 6. run with graceful shutdown
	ctx, cancel := signalCtx()
	defer cancel()

	if err := r.Start(ctx); err != nil {
		logger.Error("runner stopped", "err", err)
	}
}

func loadConfig(path string) (*config.Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var c config.Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return nil, err
	}
	// basic sane defaults
	if c.ControlIntervalSeconds == 0 {
		c.ControlIntervalSeconds = 60
	}
	return &c, nil
}

// signalCtx cancels context on SIGINT/SIGTERM
func signalCtx() (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		sigch := make(chan os.Signal, 1)
		signal.Notify(sigch, syscall.SIGINT, syscall.SIGTERM)
		<-sigch
		cancel()
	}()
	return ctx, cancel
}
