package ecpolicy

type manifestDocument struct {
	Kind     string `yaml:"kind"`
	Metadata struct {
		Name string `yaml:"name"`
	} `yaml:"metadata"`
	Spec struct {
		FailureDomain string         `yaml:"failureDomain"`
		Replicated    replicatedSpec `yaml:"replicated"`
		ErasureCoded  erasureSpec    `yaml:"erasureCoded"`
		MetadataPool  *poolSpec      `yaml:"metadataPool"`
		DataPool      *poolSpec      `yaml:"dataPool"`
		DataPools     []poolSpec     `yaml:"dataPools"`
		Storage       struct {
			Nodes []struct {
				Name    string `yaml:"name"`
				Devices []struct {
					Name string `yaml:"name"`
				} `yaml:"devices"`
			} `yaml:"nodes"`
		} `yaml:"storage"`
	} `yaml:"spec"`
}

type poolSpec struct {
	Name          string         `yaml:"name"`
	FailureDomain string         `yaml:"failureDomain"`
	Replicated    replicatedSpec `yaml:"replicated"`
	ErasureCoded  erasureSpec    `yaml:"erasureCoded"`
}

type replicatedSpec struct {
	Size int `yaml:"size"`
}

type erasureSpec struct {
	DataChunks   int `yaml:"dataChunks"`
	CodingChunks int `yaml:"codingChunks"`
}
