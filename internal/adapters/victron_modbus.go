package adapters

import (
	"context"
	"fmt"
	"math"
	"sync"
	"time"

	"github.com/goburrow/modbus"
)

const (
	victronRegisterActualSoC = 843  // scale 1 (% directly)
	victronRegisterMinSoC    = 2901 // scale 10 (% * 10)
	victronMinSoCScaleFactor = 10.0
	victronSoCMinPercent     = 0.0
	victronSoCMaxPercent     = 100.0
)

type VictronModbus struct {
	mu sync.Mutex

	address string
	unitID  byte
	timeout time.Duration

	handler *modbus.TCPClientHandler
	client  modbus.Client
}

func NewVictronModbus(addr string, unitID byte, timeout time.Duration) (*VictronModbus, error) {
	h := modbus.NewTCPClientHandler(addr)
	h.Timeout = timeout
	h.SlaveId = unitID

	return &VictronModbus{
		address: addr,
		unitID:  unitID,
		timeout: timeout,
		handler: h,
		client:  modbus.NewClient(h),
	}, nil
}

// ensure TCP connection is up. It's cheap if already connected.
func (v *VictronModbus) connect() error {
	return v.handler.Connect()
}

// optional helper if you want manual reconnect logic later
func (v *VictronModbus) closeConn() {
	_ = v.handler.Close()
}

// internal helper: read a single holding register (16-bit)
func (v *VictronModbus) readUint16(addr uint16) (uint16, error) {
	raw, err := v.client.ReadHoldingRegisters(addr, 1)
	if err != nil {
		return 0, err
	}
	if len(raw) < 2 {
		return 0, fmt.Errorf("short read: got %d bytes", len(raw))
	}
	val := uint16(raw[0])<<8 | uint16(raw[1])
	return val, nil
}

// internal helper: write a single holding register (16-bit)
func (v *VictronModbus) writeUint16(addr uint16, value uint16) error {
	// WriteSingleRegister(address, value)
	_, err := v.client.WriteSingleRegister(addr, value)
	return err
}

// ReadState implements ports.BatteryStateReader.
// Returns (actualSoC, currentMinSoC, error).
func (v *VictronModbus) ReadState(ctx context.Context) (float64, float64, error) {
	v.mu.Lock()
	defer v.mu.Unlock()

	if err := v.connect(); err != nil {
		return 0, 0, fmt.Errorf("modbus connect failed: %w", err)
	}

	select {
	case <-ctx.Done():
		return 0, 0, ctx.Err()
	default:
	}

	// actual SoC (%)
	socRaw, err := v.readUint16(victronRegisterActualSoC)
	if err != nil {
		return 0, 0, fmt.Errorf("read actual soc (%d) failed: %w", victronRegisterActualSoC, err)
	}
	actualSoC := float64(socRaw)

	// ESS min SoC (% *10)
	minRaw, err := v.readUint16(victronRegisterMinSoC)
	if err != nil {
		return 0, 0, fmt.Errorf("read ess min soc (%d) failed: %w", victronRegisterMinSoC, err)
	}
	currentMinSoC := float64(minRaw) / victronMinSoCScaleFactor

	return actualSoC, currentMinSoC, nil
}

// SetMinSoC implements ports.ESSMinSoCWriter.
// soc is in %, e.g. 23.0 means "23%".
//
// Safety / sanity:
// - clamp soc into [0,100]
// - convert to deci-percent (x10)
// - round to nearest uint16
func (v *VictronModbus) SetMinSoC(ctx context.Context, soc float64) error {
	v.mu.Lock()
	defer v.mu.Unlock()

	if err := v.connect(); err != nil {
		return fmt.Errorf("modbus connect failed: %w", err)
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
	}

	// clamp to [0,100] just to avoid nonsense writes
	if soc < victronSoCMinPercent {
		soc = victronSoCMinPercent
	}
	if soc > victronSoCMaxPercent {
		soc = victronSoCMaxPercent
	}

	scaled := soc * victronMinSoCScaleFactor // e.g. 23.0 -> 230.0
	rounded := uint16(math.Round(scaled))

	if err := v.writeUint16(victronRegisterMinSoC, rounded); err != nil {
		return fmt.Errorf("write ess min soc (%d) failed: %w", victronRegisterMinSoC, err)
	}

	return nil
}
