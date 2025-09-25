package license

import (
	"LicenseService/internal/interfaces"
	"gorm.io/gorm"
)

type LicenseRepositoryImpl struct {
	db *gorm.DB
}

func NewLicenseRepository(db *gorm.DB) interfaces.LicenseRepository {
	return &LicenseRepositoryImpl{db: db}
}
