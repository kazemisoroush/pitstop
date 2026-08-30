package ecpolicy_test

import (
	"testing"
	"testing/fstest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/kazemisoroush/pitstop/internal/ecpolicy"
)

const clusterManifest = `
apiVersion: ceph.rook.io/v1
kind: CephCluster
metadata:
  name: pitstop
spec:
  storage:
    nodes:
      - name: storage-01
        devices:
          - name: nvme0n1
          - name: nvme1n1
      - name: storage-02
        devices:
          - name: nvme0n1
      - name: storage-03
        devices:
          - name: nvme0n1
`

const poolManifest = `
apiVersion: ceph.rook.io/v1
kind: CephBlockPool
metadata:
  name: raw-landing
spec:
  failureDomain: host
  replicated:
    size: 3
---
apiVersion: ceph.rook.io/v1
kind: CephObjectStore
metadata:
  name: telemetry
spec:
  metadataPool:
    failureDomain: host
    replicated:
      size: 3
  dataPool:
    failureDomain: host
    erasureCoded:
      dataChunks: 4
      codingChunks: 2
`

func TestScanReadsPoolsAndTopologyFromRookManifests(t *testing.T) {
	// Arrange
	fileSystem := fstest.MapFS{
		"base/cluster.yaml":       {Data: []byte(clusterManifest)},
		"base/pools.yaml":         {Data: []byte(poolManifest)},
		"base/kustomization.yaml": {Data: []byte("resources:\n  - cluster.yaml\n")},
		"README.md":               {Data: []byte("not a manifest")},
	}
	scanner := ecpolicy.NewManifestScannerFromFS(fileSystem)

	// Act
	pools, topology, err := scanner.Scan()

	// Assert
	require.NoError(t, err)
	assert.Equal(t, 3, topology.HostCount)
	assert.Equal(t, 4, topology.OSDCount)
	require.Len(t, pools, 3)

	byName := make(map[string]ecpolicy.Pool, len(pools))
	for _, pool := range pools {
		byName[pool.Name] = pool
	}

	assert.Equal(t, 3, byName["raw-landing"].ReplicaSize)
	assert.Equal(t, 4, byName["telemetry/data"].DataChunks)
	assert.Equal(t, 2, byName["telemetry/data"].CodingChunks)
	assert.Equal(t, ecpolicy.FailureDomainHost, byName["telemetry/metadata"].FailureDomain)
}

func TestScanCatchesAPoolTheClusterCannotPlace(t *testing.T) {
	// Arrange
	fileSystem := fstest.MapFS{
		"cluster.yaml": {Data: []byte(clusterManifest)},
		"pool.yaml": {Data: []byte(`
apiVersion: ceph.rook.io/v1
kind: CephBlockPool
metadata:
  name: too-wide
spec:
  failureDomain: host
  erasureCoded:
    dataChunks: 8
    codingChunks: 4
`)},
	}
	scanner := ecpolicy.NewManifestScannerFromFS(fileSystem)

	// Act
	pools, topology, err := scanner.Scan()
	require.NoError(t, err)
	findings := ecpolicy.NewValidator(topology).Validate(pools)

	// Assert
	require.NotEmpty(t, findings)
	assert.Equal(t, "cannot_place", findings[0].Code)
	assert.Equal(t, "pool.yaml", findings[0].File)
}
