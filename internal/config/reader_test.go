package config_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/config"
)

func TestLoadGatewayConfigFailsWithoutCredentialsOrKeys(t *testing.T) {
	// Arrange
	reader := config.NewMapReader(map[string]string{})

	// Act
	_, err := config.LoadGatewayConfig(reader)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, config.ErrRequiredValueMissing)
}

func TestLoadGatewayConfigAppliesDefaultsAroundTheRequiredValues(t *testing.T) {
	// Arrange
	reader := config.NewMapReader(map[string]string{
		"PITSTOP_OBJECT_STORE_ACCESS_KEY_ID":     "pitstop",
		"PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY": "pitstop-secret",
		"PITSTOP_GATEWAY_API_KEYS":               "first-key, second-key",
	})

	// Act
	configuration, err := config.LoadGatewayConfig(reader)

	// Assert
	require.NoError(t, err)
	assert.Equal(t, ":8081", configuration.ListenAddress)
	assert.Equal(t, []string{"first-key", "second-key"}, configuration.APIKeys)
	assert.Equal(t, 15*time.Second, configuration.ReadTimeout)
	assert.Equal(t, "pitstop", configuration.ObjectStore.Bucket)
	assert.True(t, configuration.ObjectStore.UsePathStyle)
}

func TestLoadCompactorConfigReportsEveryUnparseableValueAtOnce(t *testing.T) {
	// Arrange
	reader := config.NewMapReader(map[string]string{
		"PITSTOP_OBJECT_STORE_ACCESS_KEY_ID":     "pitstop",
		"PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY": "pitstop-secret",
		"PITSTOP_COMPACTOR_INTERVAL":             "every-so-often",
		"PITSTOP_COMPACTOR_TARGET_SHARD_BYTES":   "loads",
	})

	// Act
	_, err := config.LoadCompactorConfig(reader)

	// Assert
	require.Error(t, err)
	assert.ErrorIs(t, err, config.ErrInvalidValue)
	assert.Contains(t, err.Error(), "PITSTOP_COMPACTOR_INTERVAL")
	assert.Contains(t, err.Error(), "PITSTOP_COMPACTOR_TARGET_SHARD_BYTES")
}
