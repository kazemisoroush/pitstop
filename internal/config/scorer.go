package config

import "time"

// ScorerConfig holds every setting the online scorer needs.
type ScorerConfig struct {
	ListenAddress        string
	ModelRefreshInterval time.Duration
	ReadTimeout          time.Duration
	WriteTimeout         time.Duration
	ShutdownTimeout      time.Duration
	APIKeys              []string
	ObjectStore          ObjectStoreConfig
}

// LoadScorerConfig reads the scorer configuration from the environment.
func LoadScorerConfig(reader *Reader) (ScorerConfig, error) {
	configuration := ScorerConfig{
		ListenAddress:        reader.String("PITSTOP_SCORER_LISTEN_ADDRESS", ":8083"),
		ModelRefreshInterval: reader.Duration("PITSTOP_SCORER_MODEL_REFRESH_INTERVAL", time.Minute),
		ReadTimeout:          reader.Duration("PITSTOP_SCORER_READ_TIMEOUT", 10*time.Second),
		WriteTimeout:         reader.Duration("PITSTOP_SCORER_WRITE_TIMEOUT", 10*time.Second),
		ShutdownTimeout:      reader.Duration("PITSTOP_SCORER_SHUTDOWN_TIMEOUT", 20*time.Second),
		APIKeys:              reader.StringSlice("PITSTOP_SCORER_API_KEYS", nil),
		ObjectStore:          LoadObjectStoreConfig(reader),
	}

	return configuration, reader.Err()
}
