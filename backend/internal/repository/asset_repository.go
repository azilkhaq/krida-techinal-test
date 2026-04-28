package repository

import (
	"asset-management/internal/domain"

	"gorm.io/gorm"
)

type assetRepository struct {
	db *gorm.DB
}

func NewAssetRepository(db *gorm.DB) domain.AssetRepository {
	return &assetRepository{db: db}
}

func (r *assetRepository) Create(asset *domain.Asset) error {
	return r.db.Create(asset).Error
}

func (r *assetRepository) FindAll(filter domain.AssetFilter) ([]domain.Asset, int64, error) {
	var assets []domain.Asset
	var total int64

	query := r.db.Model(&domain.Asset{})

	if filter.Search != "" {
		query = query.Where("name ILIKE ? OR code ILIKE ?", "%"+filter.Search+"%", "%"+filter.Search+"%")
	}
	if filter.CategoryID > 0 {
		query = query.Where("category_id = ?", filter.CategoryID)
	}
	if filter.LocationID > 0 {
		query = query.Where("location_id = ?", filter.LocationID)
	}
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.Condition != "" {
		query = query.Where("condition = ?", filter.Condition)
	}

	query.Count(&total)

	offset := (filter.Page - 1) * filter.Limit
	err := query.Preload("Category").Preload("Location").
		Offset(offset).Limit(filter.Limit).Order("id DESC").
		Find(&assets).Error

	return assets, total, err
}

func (r *assetRepository) FindByID(id uint) (*domain.Asset, error) {
	var asset domain.Asset
	err := r.db.Preload("Category").Preload("Location").First(&asset, id).Error
	if err != nil {
		return nil, err
	}
	return &asset, nil
}

func (r *assetRepository) Update(asset *domain.Asset) error {
	return r.db.Save(asset).Error
}

func (r *assetRepository) Delete(id uint) error {
	return r.db.Delete(&domain.Asset{}, id).Error
}

func (r *assetRepository) GetStats() (*domain.AssetStats, error) {
	stats := &domain.AssetStats{
		ByStatus:    make(map[string]int64),
		ByCondition: make(map[string]int64),
	}

	r.db.Model(&domain.Asset{}).Count(&stats.TotalAssets)

	var totalValue struct{ Sum float64 }
	r.db.Model(&domain.Asset{}).Select("COALESCE(SUM(purchase_cost), 0) as sum").Scan(&totalValue)
	stats.TotalValue = totalValue.Sum

	var statusCounts []struct {
		Status string
		Count  int64
	}
	r.db.Model(&domain.Asset{}).Select("status, count(*) as count").Group("status").Scan(&statusCounts)
	for _, sc := range statusCounts {
		stats.ByStatus[sc.Status] = sc.Count
	}

	var condCounts []struct {
		Condition string
		Count     int64
	}
	r.db.Model(&domain.Asset{}).Select("condition, count(*) as count").Group("condition").Scan(&condCounts)
	for _, cc := range condCounts {
		stats.ByCondition[cc.Condition] = cc.Count
	}

	r.db.Model(&domain.Asset{}).
		Select("categories.name as category_name, count(*) as count").
		Joins("JOIN categories ON categories.id = assets.category_id").
		Group("categories.name").
		Scan(&stats.ByCategory)

	return stats, nil
}

func (r *assetRepository) UpdateImageURL(id uint, url string) error {
	return r.db.Model(&domain.Asset{}).Where("id = ?", id).Update("image_url", url).Error
}

func (r *assetRepository) UpdateDocumentURL(id uint, url string) error {
	return r.db.Model(&domain.Asset{}).Where("id = ?", id).Update("document_url", url).Error
}
