package usecase

import "asset-management/internal/domain"

type LocationUsecase struct {
	repo domain.LocationRepository
}

func NewLocationUsecase(repo domain.LocationRepository) *LocationUsecase {
	return &LocationUsecase{repo: repo}
}

func (u *LocationUsecase) Create(req domain.LocationRequest) (*domain.Location, error) {
	location := &domain.Location{
		Name:    req.Name,
		Address: req.Address,
	}
	err := u.repo.Create(location)
	return location, err
}

func (u *LocationUsecase) GetAll(page, limit int, search string) ([]domain.Location, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	return u.repo.FindAll(page, limit, search)
}

func (u *LocationUsecase) GetByID(id uint) (*domain.Location, error) {
	return u.repo.FindByID(id)
}

func (u *LocationUsecase) Update(id uint, req domain.LocationRequest) (*domain.Location, error) {
	location, err := u.repo.FindByID(id)
	if err != nil {
		return nil, err
	}

	location.Name = req.Name
	location.Address = req.Address

	err = u.repo.Update(location)
	return location, err
}

func (u *LocationUsecase) Delete(id uint) error {
	return u.repo.Delete(id)
}
