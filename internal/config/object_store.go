package config

// ObjectStoreConfig describes how a service reaches the Ceph object gateway.
type ObjectStoreConfig struct {
	Endpoint            string
	Region              string
	Bucket              string
	AccessKeyIdentifier string
	SecretAccessKey     string
	UsePathStyle        bool
}

// LoadObjectStoreConfig reads the object store settings shared by every service.
func LoadObjectStoreConfig(reader *Reader) ObjectStoreConfig {
	return ObjectStoreConfig{
		Endpoint:            reader.String("PITSTOP_OBJECT_STORE_ENDPOINT", ""),
		Region:              reader.String("PITSTOP_OBJECT_STORE_REGION", "us-east-1"),
		Bucket:              reader.String("PITSTOP_OBJECT_STORE_BUCKET", "pitstop"),
		AccessKeyIdentifier: reader.RequiredString("PITSTOP_OBJECT_STORE_ACCESS_KEY_ID"),
		SecretAccessKey:     reader.RequiredString("PITSTOP_OBJECT_STORE_SECRET_ACCESS_KEY"),
		UsePathStyle:        reader.Bool("PITSTOP_OBJECT_STORE_USE_PATH_STYLE", true),
	}
}
