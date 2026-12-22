package storages

import (
	"fmt"

	"github.com/hikuga/sewerp/backend/internal/config"
)

type Manager struct {
	drivers map[string]StorageDriver
	active  string
}

func NewManager(cfg config.Config) (Manager, error) {
	drivers := make(map[string]StorageDriver)

	localDriver, err := NewLocalDriver(cfg.StorageLocalRoot)
	if err != nil {
		return Manager{}, err
	}
	drivers[localDriver.Name()] = localDriver

	if cfg.MinIOEndpoint != "" && cfg.MinIOBucket != "" {
		minioDriver := NewMinIODriver(MinIOConfig{
			Endpoint:  cfg.MinIOEndpoint,
			Bucket:    cfg.MinIOBucket,
			AccessKey: cfg.MinIOAccessKey,
			SecretKey: cfg.MinIOSecretKey,
			UseSSL:    cfg.MinIOUseSSL,
		})
		drivers[minioDriver.Name()] = minioDriver
	}

	if cfg.S3Bucket != "" {
		s3Driver := NewS3Driver(S3Config{
			Endpoint:       cfg.S3Endpoint,
			Region:         cfg.S3Region,
			Bucket:         cfg.S3Bucket,
			AccessKey:      cfg.S3AccessKey,
			SecretKey:      cfg.S3SecretKey,
			ForcePathStyle: cfg.S3ForcePathStyle,
		})
		drivers[s3Driver.Name()] = s3Driver
	}

	if cfg.GDriveAccessToken != "" {
		gd := NewGDriveDriver(GDriveConfig{
			AccessToken: cfg.GDriveAccessToken,
			FolderID:    cfg.GDriveFolderID,
		})
		drivers[gd.Name()] = gd
	}

	if cfg.OneDriveAccessToken != "" {
		od := NewOneDriveDriver(OneDriveConfig{
			AccessToken: cfg.OneDriveAccessToken,
			FolderPath:  cfg.OneDriveFolderPath,
		})
		drivers[od.Name()] = od
	}

	active := cfg.StorageDriver
	if active == "" {
		active = "local"
	}
	if _, ok := drivers[active]; !ok {
		return Manager{}, fmt.Errorf("%w: %s", ErrDriverNotFound, active)
	}

	return Manager{drivers: drivers, active: active}, nil
}

func (m Manager) Active() StorageDriver {
	return m.drivers[m.active]
}

func (m Manager) Driver(name string) (StorageDriver, error) {
	d, ok := m.drivers[name]
	if !ok {
		return nil, fmt.Errorf("%w: %s", ErrDriverNotFound, name)
	}
	return d, nil
}
