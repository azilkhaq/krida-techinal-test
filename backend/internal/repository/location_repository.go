package repository

import (
	"asset-management/internal/domain"

	"gorm.io/gorm"
)

type locationRepository struct {
	db *gorm.DB
}

func NewLocationRepository(db *gorm.DB) domain.LocationRepository {
	return &locationRepository{db: db}
}

func (r *locationRepository) Create(location *domain.Location) error {
	return r.db.Create(location).Error
}

func (r *locationRepository) FindAll(page, limit int, search string) ([]domain.Location, int64, error) {
	var locations []domain.Location
	var total int64

	query := r.db.Model(&domain.Location{})
	if search != "" {
		query = query.Where("name ILIKE ? OR address ILIKE ?", "%"+search+"%", "%"+search+"%")
	}

	query.Count(&total)

	offset := (page - 1) * limit
	err := query.Offset(offset).Limit(limit).Order("id DESC").Find(&locations).Error
	return locations, total, err
}

func (r *locationRepository) FindByID(id uint) (*domain.Location, error) {
	var location domain.Location
	err := r.db.First(&location, id).Error
	if err != nil {
		return nil, err
	}
	return &location, nil
}

func (r *locationRepository) Update(location *domain.Location) error {
	return r.db.Save(location).Error
}

func (r *locationRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Location{}, id).Error
}
