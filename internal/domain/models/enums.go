package models

// LicenseStatus — возможные состояния лицензии
type LicenseStatus string

const (
	LicenseActive      LicenseStatus = "active"
	LicenseExpired     LicenseStatus = "expired"
	LicenseNotYetValid LicenseStatus = "not_yet_valid"
	LicenseNotActive   LicenseStatus = "licence_not_active"
	LicenseViolation   LicenseStatus = "license_violation"
)
