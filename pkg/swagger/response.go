package swagger

import "LicenseService/internal/domain/models"

type GenerateLicenseResponse struct {
	Status  string                         `json:"status" example:"ok"`
	Message string                         `json:"message" example:"Successfully connected"`
	Type    string                         `json:"type" example:"object"`
	Data    models.GenerateLicenseResponse `json:"data"`
}

type CheckLicenseResponse struct {
	Status  string                      `json:"status" example:"ok"`
	Message string                      `json:"message" example:"Successfully disconnected"`
	Type    string                      `json:"type" example:"object"`
	Data    models.CheckLicenseResponse `json:"data"`
}
