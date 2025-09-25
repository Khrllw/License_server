package models

import "time"

type GenerateLicenseRequest struct {
	SystemName     string     `json:"system_name" binding:"required"`
	Contractor     string     `json:"contractor" binding:"required"`
	LicensedObject string     `json:"licensed_object" binding:"required,oneof=machine"`
	MaxCount       int        `json:"max_count" binding:"required,gt=0"`
	ValidDays      int        `json:"valid_days" binding:"required,gt=0"`
	ValidFrom      *time.Time `json:"valid_from,omitempty"` // если не указано — используется now()
}

type GenerateLicenseResponse struct {
	LicenseKey string    `json:"license_key"`
	ValidFrom  time.Time `json:"valid_from"`
	ValidTo    time.Time `json:"valid_to"`
	MaxCount   int       `json:"max_count"`
	SystemName string    `json:"system_name"`
	Contractor string    `json:"contractor"`
	Signature  string    `json:"signature"`
}
