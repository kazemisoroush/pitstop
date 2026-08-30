package ecpolicy

// Pool is one Ceph pool as a manifest declares it.
type Pool struct {
	Name          string
	SourceFile    string
	FailureDomain FailureDomain
	DataChunks    int
	CodingChunks  int
	ReplicaSize   int
}

// Erasure reports whether the pool is erasure coded rather than replicated.
func (pool Pool) Erasure() bool {
	return pool.DataChunks > 0 || pool.CodingChunks > 0
}

// RequiredDomains is how many distinct failure domains the pool needs to place at all.
func (pool Pool) RequiredDomains() int {
	if pool.Erasure() {
		return pool.DataChunks + pool.CodingChunks
	}

	return pool.ReplicaSize
}

// RawOverhead is how many raw bytes the pool consumes for every usable byte.
func (pool Pool) RawOverhead() float64 {
	if pool.Erasure() {
		if pool.DataChunks == 0 {
			return 0
		}

		return float64(pool.DataChunks+pool.CodingChunks) / float64(pool.DataChunks)
	}

	return float64(pool.ReplicaSize)
}

// SurvivableLosses is how many domains the pool can lose without losing data.
func (pool Pool) SurvivableLosses() int {
	if pool.Erasure() {
		return pool.CodingChunks
	}

	return pool.ReplicaSize - 1
}
