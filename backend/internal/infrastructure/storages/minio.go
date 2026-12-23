package storages

import "net/http"

type MinIOConfig struct {
	Endpoint   string
	Bucket     string
	AccessKey  string
	SecretKey  string
	UseSSL     bool
	HTTPClient *http.Client
}

// NewMinIODriver creates an S3-compatible path-style driver configured for MinIO.
func NewMinIODriver(cfg MinIOConfig) S3Driver {
	return NewS3Driver(S3Config{
		Endpoint:       cfg.Endpoint,
		Region:         "us-east-1",
		Bucket:         cfg.Bucket,
		AccessKey:      cfg.AccessKey,
		SecretKey:      cfg.SecretKey,
		ForcePathStyle: true,
		HTTPClient:     cfg.HTTPClient,
		DriverName:     "minio",
	})
}
