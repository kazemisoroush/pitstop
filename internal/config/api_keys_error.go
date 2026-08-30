package config

import "fmt"

var errRequiredAPIKeys = fmt.Errorf("environment variable PITSTOP_GATEWAY_API_KEYS: %w", ErrRequiredValueMissing)
