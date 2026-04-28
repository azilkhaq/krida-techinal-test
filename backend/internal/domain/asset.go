package domain

import "time"

type Asset struct {
	ID           uint      `json:"id" gorm:"primaryKey"`
	Name         string    `json:"name" gorm:"size:150;not null"`
	Code         string    `json:"code" gorm:"size:50;uniqueIndex;not null"`
	CategoryID   uint      `json:"category_id" gorm:"not null"`
	Category     Category  `json:"category" gorm:"foreignKey:CategoryID"`
	LocationID   uint      `json:"location_id" gorm:"not null"`
	Location     Location  `json:"location" gorm:"foreignKey:LocationID"`
	Status       string    `json:"status" gorm:"size:30;default:'available'"`
	Condition    string    `json:"condition" gorm:"size:30;default:'good'"`
	PurchaseDate string    `json:"purchase_date" gorm:"size:10"`
	PurchaseCost float64   `json:"purchase_cost" gorm:"default:0"`
	Description  string    `json:"description" gorm:"type:text"`
	ImageURL     string    `json:"image_url" gorm:"size:500"`
	DocumentURL  string    `json:"document_url" gorm:"size:500"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type AssetRequest struct {
	Name         string  `json:"name" binding:"required,min=3"`
	Code         string  `json:"code" binding:"required"`
	CategoryID   uint    `json:"category_id" binding:"required"`
	LocationID   uint    `json:"location_id" binding:"required"`
	Status       string  `json:"status" binding:"required,oneof=available in_use maintenance disposed"`
	Condition    string  `json:"condition" binding:"required,oneof=good fair poor"`
	PurchaseDate string  `json:"purchase_date"`
	PurchaseCost float64 `json:"purchase_cost"`
	Description  string  `json:"description"`
}

type AssetFilter struct {
	Page       int
	Limit      int
	Search     string
	CategoryID uint
	LocationID uint
	Status     string
	Condition  string
}

type AssetStats struct {
	TotalAssets    int64   `json:"total_assets"`
	TotalValue     float64 `json:"total_value"`
	ByStatus       map[string]int64 `json:"by_status"`
	ByCondition    map[string]int64 `json:"by_condition"`
	ByCategory     []CategoryCount  `json:"by_category"`
}

type CategoryCount struct {
	CategoryName string `json:"category_name"`
	Count        int64  `json:"count"`
}

type AssetRepository interface {
	Create(asset *Asset) error
	FindAll(filter AssetFilter) ([]Asset, int64, error)
	FindByID(id uint) (*Asset, error)
	Update(asset *Asset) error
	Delete(id uint) error
	GetStats() (*AssetStats, error)
	UpdateImageURL(id uint, url string) error
	UpdateDocumentURL(id uint, url string) error
}
