package entities

// StorageProvider is the backend used to persist an uploaded asset.
type StorageProvider string

const (
	StorageLocal    StorageProvider = "local"
	StorageMinIO    StorageProvider = "minio"
	StorageS3       StorageProvider = "s3"
	StorageGDrive   StorageProvider = "gdrive"
	StorageOneDrive StorageProvider = "onedrive"
)
