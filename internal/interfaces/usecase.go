package interfaces

import (
	"LicenseService/internal/domain/models"
	"LicenseService/pkg/errors"
)

type Usecases interface {
	LicenseUsecase
}

type LicenseUsecase interface {
	CheckLicense(request models.CheckLicenseRequest) (models.CheckLicenseResponse, *errors.AppError)
	GenerateLicense(request models.GenerateLicenseRequest) (models.GenerateLicenseResponse, *errors.AppError)
	ValidateAdminToken(token string) *errors.AppError
}
