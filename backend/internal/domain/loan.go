package domain

import "time"

type Loan struct {
	ID         uint       `json:"id" gorm:"primaryKey"`
	AssetID    uint       `json:"asset_id" gorm:"not null"`
	Asset      Asset      `json:"asset" gorm:"foreignKey:AssetID"`
	Borrower   string     `json:"borrower" gorm:"size:100;not null"`
	BorrowDate time.Time  `json:"borrow_date" gorm:"not null"`
	ReturnDate *time.Time `json:"return_date"`
	Notes      string     `json:"notes" gorm:"type:text"`
	Status     string     `json:"status" gorm:"size:20;default:'borrowed'"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

type LoanRequest struct {
	AssetID    uint   `json:"asset_id" binding:"required"`
	Borrower   string `json:"borrower" binding:"required,min=3"`
	BorrowDate string `json:"borrow_date" binding:"required"`
	Notes      string `json:"notes"`
}

type ReturnRequest struct {
	ReturnDate string `json:"return_date" binding:"required"`
	Notes      string `json:"notes"`
}

type LoanRepository interface {
	Create(loan *Loan) error
	FindAll(page, limit int) ([]Loan, int64, error)
	FindByID(id uint) (*Loan, error)
	Update(loan *Loan) error
	FindActiveByAssetID(assetID uint) (*Loan, error)
}
