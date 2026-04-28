package usecase

import (
	"errors"
	"fmt"
	"time"

	"asset-management/internal/domain"
)

type LoanUsecase struct {
	loanRepo  domain.LoanRepository
	assetRepo domain.AssetRepository
}

func NewLoanUsecase(loanRepo domain.LoanRepository, assetRepo domain.AssetRepository) *LoanUsecase {
	return &LoanUsecase{loanRepo: loanRepo, assetRepo: assetRepo}
}

func (u *LoanUsecase) Create(req domain.LoanRequest) (*domain.Loan, error) {
	asset, err := u.assetRepo.FindByID(req.AssetID)
	if err != nil {
		return nil, errors.New("asset not found")
	}

	if asset.Status != "available" {
		return nil, errors.New("asset is not available for loan")
	}

	borrowDate, err := time.Parse("2006-01-02", req.BorrowDate)
	if err != nil {
		return nil, errors.New("invalid borrow date format")
	}

	loan := &domain.Loan{
		AssetID:    req.AssetID,
		Borrower:   req.Borrower,
		BorrowDate: borrowDate,
		Notes:      req.Notes,
		Status:     "borrowed",
	}

	if err := u.loanRepo.Create(loan); err != nil {
		return nil, err
	}

	asset.Status = "in_use"
	if err := u.assetRepo.Update(asset); err != nil {
		return nil, fmt.Errorf("failed to update asset status: %w", err)
	}

	return loan, nil
}

func (u *LoanUsecase) GetAll(page, limit int) ([]domain.Loan, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	return u.loanRepo.FindAll(page, limit)
}

func (u *LoanUsecase) Return(id uint, req domain.ReturnRequest) (*domain.Loan, error) {
	loan, err := u.loanRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("loan not found")
	}

	if loan.Status == "returned" {
		return nil, errors.New("loan already returned")
	}

	returnDate, err := time.Parse("2006-01-02", req.ReturnDate)
	if err != nil {
		return nil, errors.New("invalid return date format")
	}

	loan.ReturnDate = &returnDate
	loan.Status = "returned"
	if req.Notes != "" {
		loan.Notes = req.Notes
	}

	if err := u.loanRepo.Update(loan); err != nil {
		return nil, err
	}

	asset, err := u.assetRepo.FindByID(loan.AssetID)
	if err != nil {
		return nil, fmt.Errorf("failed to find asset: %w", err)
	}

	asset.Status = "available"
	if err := u.assetRepo.Update(asset); err != nil {
		return nil, fmt.Errorf("failed to update asset status: %w", err)
	}

	return loan, nil
}
