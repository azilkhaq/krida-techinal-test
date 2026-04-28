package domain

import "time"

type Category struct {
	ID          uint      `json:"id" gorm:"primaryKey"`
	Name        string    `json:"name" gorm:"size:100;not null"`
	Description string    `json:"description" gorm:"size:255"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type CategoryRequest struct {
	Name        string `json:"name" binding:"required,min=2"`
	Description string `json:"description"`
}

type CategoryRepository interface {
	Create(category *Category) error
	FindAll(page, limit int, search string) ([]Category, int64, error)
	FindByID(id uint) (*Category, error)
	Update(category *Category) error
	Delete(id uint) error
}
