package domain

import "time"

type Location struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	Name      string    `json:"name" gorm:"size:100;not null"`
	Address   string    `json:"address" gorm:"size:255"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type LocationRequest struct {
	Name    string `json:"name" binding:"required,min=2"`
	Address string `json:"address"`
}

type LocationRepository interface {
	Create(location *Location) error
	FindAll(page, limit int, search string) ([]Location, int64, error)
	FindByID(id uint) (*Location, error)
	Update(location *Location) error
	Delete(id uint) error
}
