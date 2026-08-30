package config

import "time"

// GatewayConfig holds every setting the ingest gateway needs.
type GatewayConfig struct {
	ListenAddress    string
	APIKeys          []string
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	ShutdownTimeout  time.Duration
	MaximumBodyBytes int64
	ObjectStore      ObjectStoreConfig
}

// LoadGatewayConfig reads the ingest gateway configuration from the environment.
func LoadGatewayConfig(reader *Reader) (GatewayConfig, error) {
	configuration := GatewayConfig{
		ListenAddress:    reader.String("PITSTOP_GATEWAY_LISTEN_ADDRESS", ":8081"),
		APIKeys:          reader.StringSlice("PITSTOP_GATEWAY_API_KEYS", nil),
		ReadTimeout:      reader.Duration("PITSTOP_GATEWAY_READ_TIMEOUT", 15*time.Second),
		WriteTimeout:     reader.Duration("PITSTOP_GATEWAY_WRITE_TIMEOUT", 15*time.Second),
		ShutdownTimeout:  reader.Duration("PITSTOP_GATEWAY_SHUTDOWN_TIMEOUT", 20*time.Second),
		MaximumBodyBytes: reader.Int64("PITSTOP_GATEWAY_MAXIMUM_BODY_BYTES", 16<<20),
		ObjectStore:      LoadObjectStoreConfig(reader),
	}

	if len(configuration.APIKeys) == 0 {
		reader.failures = append(reader.failures, errRequiredAPIKeys)
	}

	return configuration, reader.Err()
}
