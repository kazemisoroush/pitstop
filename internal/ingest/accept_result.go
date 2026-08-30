package ingest

// AcceptResult describes what one accepted upload became in the lake.
type AcceptResult struct {
	ObjectKey       string `json:"object_key"`
	ReadingCount    int    `json:"reading_count"`
	CompressedBytes int    `json:"compressed_bytes"`
	Partition       string `json:"partition"`
}
