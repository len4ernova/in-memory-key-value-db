package configuration

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestNonExistFile(t *testing.T) {
	t.Parallel()
	cfg, err := Load("test_data/non_exist_config.yaml")
	require.Error(t, err)
	require.Nil(t, cfg)
}
func TestLoadWithEmptyFilename(t *testing.T) {
	t.Parallel()
	cfg, err := Load("")
	require.NoError(t, err)
	require.NotNil(t, cfg)
}
func TestLoadEmptyFile(t *testing.T) {
	t.Parallel()
	cfg, err := Load("test_data/empty_config.yaml")
	require.NoError(t, err)
	require.NotNil(t, cfg)
}

func TesLoadConfig(t *testing.T) {
	t.Parallel()
	cfg, err := Load("test_data/config.yaml")
	require.NoError(t, err)
	require.Equal(t, "in_memory", cfg.Engine.Type)
	require.Equal(t, 100, cfg.WAL.FlushingBatchSize)
	require.Equal(t, time.Millisecond*10, cfg.WAL.TlushingBatchTimeout)
	require.Equal(t, "10MB", cfg.WAL.MaxSegmentSize)
	require.Equal(t, "/data/spider/wal", cfg.WAL.DataDirectory)

	require.Equal(t, "127.0.0.1:3223", cfg.Network.Address)
	require.Equal(t, 100, cfg.Network.MaxConnections)
	require.Equal(t, 5*time.Minute, cfg.Network.Address)

	require.Equal(t, "info", cfg.Logging.Level)
	require.Equal(t, "/log/output.log", cfg.Logging.Output)

}
