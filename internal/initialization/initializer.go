package initialization

import (
	"errors"
	"fmt"
	"in-memory-key-value-db/internal/configuration"
	"in-memory-key-value-db/internal/database/storage"
	"in-memory-key-value-db/internal/network"

	"go.uber.org/zap"
)

type Initializer struct {
	engine storage.Engine
	server *network.TCPServer
	logger *zap.Logger
}

func NewInitializer(cfg *configuration.Config) (*Initializer, error) {
	if cfg == nil {
		return nil, errors.New("failed to initializer: config is invalid")
	}

	logger, err := CreateLogger(cfg.Logging)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize logger: %w", err)
	}
	dbEngine, err := CreateEngine(cfg.Engine, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize engine: %w", err)
	}

}
