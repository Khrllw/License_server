package models

import "time"

type CheckLicenseRequest struct {
	LicenseKey   string `json:"license_key" binding:"required"`
	CurrentCount int    `json:"current_count" binding:"required,gte=0"`
}

type CheckLicenseResponse struct {
	Allowed   bool          `json:"allowed"`
	MaxCount  int           `json:"max_count"`
	ValidFrom time.Time     `json:"valid_from"`
	ValidTo   time.Time     `json:"valid_to"`
	Status    LicenseStatus `json:"status"`    // one of: active, expired, not_yet_valid, invalid_key
	Signature string        `json:"signature"` // HMAC-SHA256
}
