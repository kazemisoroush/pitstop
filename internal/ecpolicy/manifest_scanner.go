package ecpolicy

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	kindCephCluster     = "CephCluster"
	kindCephBlockPool   = "CephBlockPool"
	kindCephObjectStore = "CephObjectStore"
	kindCephFilesystem  = "CephFilesystem"

	defaultFailureDomain = FailureDomainHost
)

// ManifestScanner reads Rook manifests and reports the pools and topology they declare.
type ManifestScanner struct {
	fileSystem fs.FS
}

// NewManifestScanner builds a scanner over a directory of Kubernetes manifests.
func NewManifestScanner(root string) *ManifestScanner {
	return &ManifestScanner{fileSystem: os.DirFS(root)}
}

// NewManifestScannerFromFS builds a scanner over any file system, for tests.
func NewManifestScannerFromFS(fileSystem fs.FS) *ManifestScanner {
	return &ManifestScanner{fileSystem: fileSystem}
}

// Scan returns every declared pool and the topology the manifests describe.
func (scanner *ManifestScanner) Scan() ([]Pool, Topology, error) {
	pools := make([]Pool, 0)
	topology := Topology{}

	err := fs.WalkDir(scanner.fileSystem, ".", func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return fmt.Errorf("walk %q: %w", path, walkErr)
		}

		if entry.IsDir() || !isYAMLFile(path) {
			return nil
		}

		filePools, fileTopology, parseErr := scanner.scanFile(path)
		if parseErr != nil {
			return fmt.Errorf("scan %q: %w", path, parseErr)
		}

		pools = append(pools, filePools...)
		topology.HostCount += fileTopology.HostCount
		topology.OSDCount += fileTopology.OSDCount

		return nil
	})
	if err != nil {
		return nil, Topology{}, fmt.Errorf("scan manifests: %w", err)
	}

	return pools, topology, nil
}

func (scanner *ManifestScanner) scanFile(path string) ([]Pool, Topology, error) {
	handle, err := scanner.fileSystem.Open(path)
	if err != nil {
		return nil, Topology{}, fmt.Errorf("open manifest: %w", err)
	}
	defer func() { _ = handle.Close() }()

	pools := make([]Pool, 0)
	topology := Topology{}
	decoder := yaml.NewDecoder(handle)

	for {
		var document manifestDocument

		decodeErr := decoder.Decode(&document)
		if errors.Is(decodeErr, io.EOF) {
			break
		}

		if decodeErr != nil {
			return nil, Topology{}, fmt.Errorf("decode manifest document: %w", decodeErr)
		}

		documentPools, documentTopology := poolsFromDocument(document, path)
		pools = append(pools, documentPools...)
		topology.HostCount += documentTopology.HostCount
		topology.OSDCount += documentTopology.OSDCount
	}

	return pools, topology, nil
}

func poolsFromDocument(document manifestDocument, path string) ([]Pool, Topology) {
	switch document.Kind {
	case kindCephCluster:
		topology := Topology{HostCount: len(document.Spec.Storage.Nodes)}
		for _, node := range document.Spec.Storage.Nodes {
			topology.OSDCount += len(node.Devices)
		}

		return nil, topology

	case kindCephBlockPool:
		return []Pool{{
			Name:          document.Metadata.Name,
			SourceFile:    path,
			FailureDomain: resolveFailureDomain(document.Spec.FailureDomain),
			DataChunks:    document.Spec.ErasureCoded.DataChunks,
			CodingChunks:  document.Spec.ErasureCoded.CodingChunks,
			ReplicaSize:   document.Spec.Replicated.Size,
		}}, Topology{}

	case kindCephObjectStore, kindCephFilesystem:
		pools := make([]Pool, 0)

		if document.Spec.MetadataPool != nil {
			pools = append(pools, poolFromSpec(*document.Spec.MetadataPool, document.Metadata.Name+"/metadata", path, document.Spec.FailureDomain))
		}

		if document.Spec.DataPool != nil {
			pools = append(pools, poolFromSpec(*document.Spec.DataPool, document.Metadata.Name+"/data", path, document.Spec.FailureDomain))
		}

		for index, dataPool := range document.Spec.DataPools {
			name := fmt.Sprintf("%s/data-%d", document.Metadata.Name, index)
			if dataPool.Name != "" {
				name = fmt.Sprintf("%s/%s", document.Metadata.Name, dataPool.Name)
			}

			pools = append(pools, poolFromSpec(dataPool, name, path, document.Spec.FailureDomain))
		}

		return pools, Topology{}

	default:
		return nil, Topology{}
	}
}

func poolFromSpec(specification poolSpec, name string, path string, inheritedFailureDomain string) Pool {
	failureDomain := specification.FailureDomain
	if failureDomain == "" {
		failureDomain = inheritedFailureDomain
	}

	return Pool{
		Name:          name,
		SourceFile:    path,
		FailureDomain: resolveFailureDomain(failureDomain),
		DataChunks:    specification.ErasureCoded.DataChunks,
		CodingChunks:  specification.ErasureCoded.CodingChunks,
		ReplicaSize:   specification.Replicated.Size,
	}
}

func resolveFailureDomain(declared string) FailureDomain {
	if declared == "" {
		return defaultFailureDomain
	}

	return FailureDomain(declared)
}

func isYAMLFile(path string) bool {
	extension := strings.ToLower(filepath.Ext(path))

	return extension == ".yaml" || extension == ".yml"
}
