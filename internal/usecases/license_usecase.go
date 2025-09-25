package usecases

import (
	"LicenseService/internal/config"
	"LicenseService/internal/domain/entities"
	"LicenseService/internal/domain/models"
	"LicenseService/internal/interfaces"
	"LicenseService/pkg/errors"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"github.com/google/uuid"
	"net/http"
	"strings"
	"time"
)

type LicenseUsecase struct {
	Repo       interfaces.LicenseRepository
	AdminToken string
	HashKey    string
}

func NewLicenseUsecase(r interfaces.LicenseRepository, cfg *config.Config) *LicenseUsecase {
	return &LicenseUsecase{
		AdminToken: cfg.App.AdminToken,
		HashKey:    cfg.App.HashKey,
		Repo:       r,
	}
}

func (u *LicenseUsecase) CheckLicense(req models.CheckLicenseRequest) (models.CheckLicenseResponse, *errors.AppError) {
	empty := models.CheckLicenseResponse{}
	license, appErr := u.GetLicense(req.LicenseKey)
	if appErr != nil {
		return empty, appErr
	}

	license, status, appErr := u.updateLicenseIfNeeded(license)
	if appErr != nil {
		return empty, appErr
	}
	if req.CurrentCount > license.MaxCount {
		status = models.LicenseViolation
	}

	resp := models.CheckLicenseResponse{
		MaxCount:  license.MaxCount,
		ValidFrom: license.ValidFrom,
		ValidTo:   license.ValidTo,
		Allowed:   license.IsActive,
		Status:    status,
	}

	// Генерация HMAC-подписи
	signature, err := u.generateSignatureForCheck(resp)
	if err != nil {
		return models.CheckLicenseResponse{}, &errors.AppError{
			Err:          err,
			Code:         500,
			Message:      "Internal server error",
			IsUserFacing: false,
		}
	}
	resp.Signature = signature

	return resp, nil
}

// GenerateLicense создаёт новую лицензию
func (u *LicenseUsecase) GenerateLicense(req models.GenerateLicenseRequest) (models.GenerateLicenseResponse, *errors.AppError) {
	empty := models.GenerateLicenseResponse{}

	var validFrom *time.Time
	if req.ValidFrom != nil {
		validFrom = req.ValidFrom
	} else {
		t := time.Now().UTC()
		validFrom = &t
	}
	validTo := validFrom.Add(time.Duration(req.ValidDays) * 24 * time.Hour)

	// Генерируем уникальный лицензионный ключ в формате MACH-XXXX-XXXX-XXXX
	licenseKey := generateLicenseKey()

	license := entities.License{
		ID:             uuid.New(),
		LicenseKey:     licenseKey,
		SystemName:     req.SystemName,
		Contractor:     req.Contractor,
		LicensedObject: req.LicensedObject,
		MaxCount:       req.MaxCount,
		ValidFrom:      *validFrom,
		ValidTo:        validTo,
		IsActive:       true,
		CreatedAt:      time.Now().UTC(),
	}

	// Сохраняем лицензию в БД
	_, err := u.Repo.CreateLicense(license)
	if err != nil {
		return empty, errors.NewAppError(500, "failed to create license", err, false)
	}
	license, _, appErr := u.updateLicenseIfNeeded(license)
	if appErr != nil {
		return empty, appErr
	}

	resp := models.GenerateLicenseResponse{
		LicenseKey: licenseKey,
		ValidFrom:  *validFrom,
		ValidTo:    validTo,
		MaxCount:   req.MaxCount,
		SystemName: req.SystemName,
		Contractor: req.Contractor,
	}

	// Генерация HMAC-подписи
	signature, err := u.generateSignatureForGenerate(resp)
	if err != nil {
		return models.GenerateLicenseResponse{}, &errors.AppError{
			Err:          err,
			Code:         500,
			Message:      "Internal server error",
			IsUserFacing: false,
		}
	}
	resp.Signature = signature

	return resp, nil
}

// ValidateAdminToken проверяет корректность переданного токена
func (u *LicenseUsecase) ValidateAdminToken(token string) *errors.AppError {
	if strings.TrimSpace(token) != "" && token == u.AdminToken {
		return nil
	} else {
		return errors.NewAppError(http.StatusUnauthorized, "invalid admin token", nil, true)
	}
}

func (u *LicenseUsecase) GetLicense(licenseKey string) (license entities.License, err *errors.AppError) {
	empty := entities.License{}
	license, appErr := u.Repo.GetByLicenseKey(licenseKey)
	if appErr != nil {
		if errors.Is(appErr, errors.ErrNotFound) {
			return empty, &errors.AppError{
				Err:          err,
				Code:         errors.NotFoundErrorCode,
				Message:      "license not found",
				IsUserFacing: false,
			}
		}
		return empty, &errors.AppError{
			Err:          err,
			Code:         errors.InternalServerErrorCode,
			Message:      errors.InternalServerError,
			IsUserFacing: true,
		}
	}
	return license, nil
}

func (u *LicenseUsecase) updateLicenseIfNeeded(license entities.License) (entities.License, models.LicenseStatus, *errors.AppError) {
	empty := entities.License{}

	now := time.Now().UTC()
	var newStatus models.LicenseStatus
	switch {
	case !license.IsActive:
		newStatus = models.LicenseNotActive
	case now.Before(license.ValidFrom):
		newStatus = models.LicenseNotYetValid
	case now.After(license.ValidTo):
		newStatus = models.LicenseExpired
	default:
		newStatus = models.LicenseActive
	}

	newIsActive := newStatus == models.LicenseActive
	if license.IsActive != newIsActive {
		license.IsActive = newIsActive
		if id, appErr := u.Repo.UpdateLicense(license.ID, map[string]interface{}{"is_active": newIsActive}); appErr != nil {
			return empty, newStatus, errors.NewAppError(http.StatusInternalServerError, "failed to update license status", appErr, true)
		} else if license, appErr = u.Repo.GetLicenseByID(*id); appErr != nil {
			return empty, newStatus, errors.NewAppError(http.StatusInternalServerError, "failed to update license status", appErr, true)
		}
	}

	return license, newStatus, nil
}

// generateSignature формирует HMAC-SHA256 подпись по каноническому JSON
func (u *LicenseUsecase) generateSignatureForCheck(resp models.CheckLicenseResponse) (string, error) {
	// Преобразуем в map[string]interface{} без поля Signature
	data := map[string]interface{}{
		"allowed":    resp.Allowed,
		"max_count":  resp.MaxCount,
		"valid_from": resp.ValidFrom.Format(time.RFC3339),
		"valid_to":   resp.ValidTo.Format(time.RFC3339),
		"status":     resp.Status,
	}

	canonicalJSON, err := canonicalJSON(data)
	if err != nil {
		return "", err
	}

	h := hmac.New(sha256.New, []byte(u.HashKey))
	h.Write(canonicalJSON)
	return hex.EncodeToString(h.Sum(nil)), nil
}

// generateSignature формирует HMAC-SHA256 подпись по каноническому JSON
func (u *LicenseUsecase) generateSignatureForGenerate(resp models.GenerateLicenseResponse) (string, error) {
	// Преобразуем в map[string]interface{} без поля Signature
	data := map[string]interface{}{
		"license_key": resp.LicenseKey,
		"valid_from":  resp.ValidFrom.Format(time.RFC3339),
		"valid_to":    resp.ValidTo.Format(time.RFC3339),
		"max_count":   resp.MaxCount,
		"system_name": resp.SystemName,
		"contractor":  resp.Contractor,
	}

	canonicalJSON, err := canonicalJSON(data)
	if err != nil {
		return "", err
	}

	h := hmac.New(sha256.New, []byte(u.HashKey))
	h.Write(canonicalJSON)
	return hex.EncodeToString(h.Sum(nil)), nil
}
