package repository

import (
	"asset-management/internal/domain"

	"gorm.io/gorm"
)

type loanRepository struct {
	db *gorm.DB
}

func NewLoanRepository(db *gorm.DB) domain.LoanRepository {
	return &loanRepository{db: db}
}

func (r *loanRepository) Create(loan *domain.Loan) error {
	return r.db.Create(loan).Error
}

func (r *loanRepository) FindAll(page, limit int) ([]domain.Loan, int64, error) {
	var loans []domain.Loan
	var total int64

	r.db.Model(&domain.Loan{}).Count(&total)

	offset := (page - 1) * limit
	err := r.db.Preload("Asset").Preload("Asset.Category").
		Offset(offset).Limit(limit).Order("id DESC").
		Find(&loans).Error

	return loans, total, err
}

func (r *loanRepository) FindByID(id uint) (*domain.Loan, error) {
	var loan domain.Loan
	err := r.db.Preload("Asset").First(&loan, id).Error
	if err != nil {
		return nil, err
	}
	return &loan, nil
}

func (r *loanRepository) Update(loan *domain.Loan) error {
	return r.db.Save(loan).Error
}

func (r *loanRepository) FindActiveByAssetID(assetID uint) (*domain.Loan, error) {
	var loan domain.Loan
	err := r.db.Where("asset_id = ? AND status = ?", assetID, "borrowed").First(&loan).Error
	if err != nil {
		return nil, err
	}
	return &loan, nil
}
