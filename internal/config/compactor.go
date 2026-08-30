package config

import "time"

// CompactorConfig holds every setting the compactor needs.
type CompactorConfig struct {
	ListenAddress       string
	Interval            time.Duration
	Lookback            time.Duration
	TargetShardBytes    int64
	RawRetention        time.Duration
	ShutdownTimeout     time.Duration
	DeleteRawAfterShard bool
	ObjectStore         ObjectStoreConfig
}

// LoadCompactorConfig reads the compactor configuration from the environment.
func LoadCompactorConfig(reader *Reader) (CompactorConfig, error) {
	configuration := CompactorConfig{
		ListenAddress:       reader.String("PITSTOP_COMPACTOR_LISTEN_ADDRESS", ":8082"),
		Interval:            reader.Duration("PITSTOP_COMPACTOR_INTERVAL", 5*time.Minute),
		Lookback:            reader.Duration("PITSTOP_COMPACTOR_LOOKBACK", 48*time.Hour),
		TargetShardBytes:    reader.Int64("PITSTOP_COMPACTOR_TARGET_SHARD_BYTES", 128<<20),
		RawRetention:        reader.Duration("PITSTOP_COMPACTOR_RAW_RETENTION", 24*time.Hour),
		ShutdownTimeout:     reader.Duration("PITSTOP_COMPACTOR_SHUTDOWN_TIMEOUT", 30*time.Second),
		DeleteRawAfterShard: reader.Bool("PITSTOP_COMPACTOR_DELETE_RAW_AFTER_SHARD", true),
		ObjectStore:         LoadObjectStoreConfig(reader),
	}

	return configuration, reader.Err()
}
