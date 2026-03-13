package configuration

import (
	"fmt"
	"os"
	"time"

	"github.com/ghodss/yaml"
)

type Config struct {
	Engine  *EngeneConfig `yaml:"engine"`
	WAL     *WALConfig    `yaml:"wal"`
	Network *Networking   `yaml:"network"`
	Logging *LogginConfig `yaml:"logging"`
}
type EngeneConfig struct {
	Type string `yaml:"type"`
}
type WALConfig struct {
	FlushingBatchSize    int    `yaml:"flushing_batch_size"`
	TlushingBatchTimeout string `yaml:"flushing_batch_timeout"`
	MaxSegmentSize       string `yaml:"max_segment_size"`
	DataDirectory        string `yaml:"data_directory"`
}

type Networking struct {
	Address        string        `yaml:"address"`
	MaxConnections int           `yaml:"max_connections"`
	MaxMessageSize int           `yaml:"max_message_size"`
	IdleTimeout    time.Duration `yaml:"idle_timeout"`
}
type LogginConfig struct {
	Level  string `yaml:"level"`
	Output string `yaml:"output"`
}

func Load(filename string) (*Config, error) {
	if filename == "" {
		return &Config{}, nil
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf("faild to load config: %w", err)
	}

	var config Config
	if err = yaml.Unmarshal(data, &config); err != nil {
		return nil, fmt.Errorf("failed to parse confeg: %w", err)
	}
	return &config, nil
}
