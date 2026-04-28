package usecase

import "asset-management/internal/domain"

type CategoryUsecase struct {
	repo domain.CategoryRepository
}

func NewCategoryUsecase(repo domain.CategoryRepository) *CategoryUsecase {
	return &CategoryUsecase{repo: repo}
}

func (u *CategoryUsecase) Create(req domain.CategoryRequest) (*domain.Category, error) {
	category := &domain.Category{
		Name:        req.Name,
		Description: req.Description,
	}
	err := u.repo.Create(category)
	return category, err
}

func (u *CategoryUsecase) GetAll(page, limit int, search string) ([]domain.Category, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	return u.repo.FindAll(page, limit, search)
}

func (u *CategoryUsecase) GetByID(id uint) (*domain.Category, error) {
	return u.repo.FindByID(id)
}

func (u *CategoryUsecase) Update(id uint, req domain.CategoryRequest) (*domain.Category, error) {
	category, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	category.Name = req.Name
	category.Description = req.Description

	err = u.repo.Update(category)
	return category, err
}

func (u *CategoryUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
