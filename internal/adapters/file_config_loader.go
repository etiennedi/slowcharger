package adapters

import (
	"os"

	"github.com/etiennedi/slowcharger/internal/config"
	"gopkg.in/yaml.v3"
)

// FileConfigLoader loads configuration from a YAML file
type FileConfigLoader struct {
	path string
}

// NewFileConfigLoader creates a new file-based config loader
func NewFileConfigLoader(path string) *FileConfigLoader {
	return &FileConfigLoader{path: path}
}

// Load reads and parses the config file
func (f *FileConfigLoader) Load() (*config.Config, error) {
	b, err := os.ReadFile(f.path)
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
