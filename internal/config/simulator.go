package config

import "time"

// SimulatorConfig holds every setting the fleet simulator needs.
type SimulatorConfig struct {
	GatewayBaseURL   string
	APIKey           string
	DeviceCount      int
	SampleInterval   time.Duration
	BatchInterval    time.Duration
	TimeAcceleration float64
	RandomSeed       int64
	RequestTimeout   time.Duration
}

// LoadSimulatorConfig reads the fleet simulator configuration from the environment.
func LoadSimulatorConfig(reader *Reader) (SimulatorConfig, error) {
	configuration := SimulatorConfig{
		GatewayBaseURL:   reader.String("PITSTOP_SIMULATOR_GATEWAY_BASE_URL", "http://localhost:8081"),
		APIKey:           reader.RequiredString("PITSTOP_SIMULATOR_API_KEY"),
		DeviceCount:      reader.Int("PITSTOP_SIMULATOR_DEVICE_COUNT", 25),
		SampleInterval:   reader.Duration("PITSTOP_SIMULATOR_SAMPLE_INTERVAL", 100*time.Millisecond),
		BatchInterval:    reader.Duration("PITSTOP_SIMULATOR_BATCH_INTERVAL", 10*time.Second),
		TimeAcceleration: reader.Float64("PITSTOP_SIMULATOR_TIME_ACCELERATION", 720),
		RandomSeed:       reader.Int64("PITSTOP_SIMULATOR_RANDOM_SEED", 20260830),
		RequestTimeout:   reader.Duration("PITSTOP_SIMULATOR_REQUEST_TIMEOUT", 30*time.Second),
	}

	return configuration, reader.Err()
}
