package config

type Config struct {
	Active                 bool    `yaml:"active"`                   // whether control is active
	ControlIntervalSeconds int     `yaml:"control_interval_seconds"` // e.g. 60
	DesiredMinSoC          float64 `yaml:"desired_min_soc"`          // e.g. 35.0 (%)
	ModbusHost             string  `yaml:"modbus_host"`
	ModbusPort             int     `yaml:"modbus_port"`
}
