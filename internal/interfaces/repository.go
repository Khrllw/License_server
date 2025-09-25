package interfaces

import (
	"LicenseService/internal/domain/entities"
	"github.com/google/uuid"
)

type Repository interface {
	LicenseRepository
}

type LicenseRepository interface {
	CreateLicense(pc entities.License) (*uuid.UUID, error)
	GetLicenseByID(id uuid.UUID) (entities.License, error)
	UpdateLicense(id uuid.UUID, updateMap map[string]interface{}) (*uuid.UUID, error)
	DeleteLicense(id uuid.UUID) error
	GetByLicenseKey(key string) (entities.License, error)
}
