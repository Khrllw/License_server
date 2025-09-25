package entities

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
	"time"
)

// License представляет лицензию в системе
type License struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	LicenseKey     string    `gorm:"type:text;unique;not null" json:"license_key"`
	SystemName     string    `gorm:"type:text;not null" json:"system_name"`
	Contractor     string    `gorm:"type:text;not null" json:"contractor"`
	LicensedObject string    `gorm:"type:text;not null" json:"licensed_object"`
	MaxCount       int       `gorm:"type:integer;not null;check:max_count_check,max_count > 0" json:"max_count"`
	ValidFrom      time.Time `gorm:"type:timestamptz;not null" json:"valid_from"`
	ValidTo        time.Time `gorm:"type:timestamptz;not null" json:"valid_to"`
	IsActive       bool      `gorm:"not null" json:"is_active"`
	CreatedAt      time.Time `gorm:"autoCreateTime" json:"created_at"`
}

func (l *License) BeforeCreate(tx *gorm.DB) (err error) {
	if l.ID == uuid.Nil {
		l.ID = uuid.New()
	}

	if l.LicenseKey == "" {
		return gorm.ErrInvalidData
	}
	if l.LicensedObject != "machine" {
		return gorm.ErrInvalidData
	}
	if l.MaxCount <= 0 {
		return gorm.ErrInvalidData
	}
	if l.ValidTo.Before(l.ValidFrom) || l.ValidFrom.IsZero() || l.ValidTo.IsZero() {
		return gorm.ErrInvalidData
	}
	if l.SystemName == "" {
		return gorm.ErrInvalidData
	}
	if l.Contractor == "" {
		return gorm.ErrInvalidData
	}

	return nil
}
