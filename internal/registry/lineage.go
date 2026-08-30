package registry

// Lineage records exactly which bytes produced a model.
type Lineage struct {
	ShardKeys         []string `json:"shard_keys"`
	ShardDigest       string   `json:"shard_digest"`
	ReadingCount      int      `json:"reading_count"`
	TrainingDeviceIDs []string `json:"training_device_identifiers"`
}
