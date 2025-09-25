package usecases

import (
	"LicenseService/internal/config"
	"LicenseService/internal/interfaces"
)

type UseCases struct {
	interfaces.LicenseUsecase
}

func NewUsecases(r interfaces.Repository, cfg *config.Config) interfaces.Usecases {
	return &UseCases{
		NewLicenseUsecase(r, cfg),
	}
}
