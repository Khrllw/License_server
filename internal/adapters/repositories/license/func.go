package license

import (
	"LicenseService/internal/domain/entities"
	"LicenseService/pkg/errors"
	"fmt"
	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *LicenseRepositoryImpl) CreateLicense(l entities.License) (*uuid.UUID, error) {
	op := "repo.License.CreateLicense"

	err := r.db.Clauses(clause.Returning{}).Create(&l).Error
	if err != nil {
		return nil, errors.NewDBError(op, err)
	}

	return &l.ID, nil
}

func (r *LicenseRepositoryImpl) GetLicenseByID(id uuid.UUID) (entities.License, error) {
	op := "repo.License.GetLicenseByID"

	var l entities.License
	err := r.db.First(&l, "ID = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entities.License{}, errors.NewDBError(op, errors.ErrNotFound)
		}
		return entities.License{}, errors.NewDBError(op, err)
	}

	return l, nil
}

func (r *LicenseRepositoryImpl) UpdateLicense(id uuid.UUID, updateMap map[string]interface{}) (*uuid.UUID, error) {
	op := "repo.License.UpdateLicense"

	var updated entities.License
	result := r.db.
		Clauses(clause.Returning{}).
		Model(&updated).
		Where("ID = ?", id).
		Updates(updateMap)

	if result.Error != nil {
		return nil, errors.NewDBError(op, result.Error)
	}
	if result.RowsAffected == 0 {
		return nil, errors.NewDBError(op, fmt.Errorf("%s: %w", op, errors.ErrEmptyAction))
	}

	return &updated.ID, nil
}

func (r *LicenseRepositoryImpl) DeleteLicense(id uuid.UUID) error {
	op := "repo.License.DeleteLicense"

	result := r.db.Delete(&entities.License{}, "ID = ?", id)
	if result.Error != nil {
		return errors.NewDBError(op, result.Error)
	}
	if result.RowsAffected == 0 {
		return errors.NewDBError(op, fmt.Errorf("%s: %w", op, errors.ErrEmptyAction))
	}

	return nil
}

func (r *LicenseRepositoryImpl) GetByLicenseKey(key string) (entities.License, error) {
	op := "repo.License.GetByLicenseKey"

	var license entities.License
	err := r.db.First(&license, "license_key = ?", key).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return entities.License{}, errors.NewDBError(op, errors.ErrNotFound)
		}
		return entities.License{}, errors.NewDBError(op, err)
	}

	return license, nil
}
