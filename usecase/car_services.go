package usecase

import "github.com/mil-ast/odo24_mobile_backend/domain"

type CarServices struct {
	repo CarServiceRepository
}

func NewCarServices(repo CarServiceRepository) *CarServices {
	return &CarServices{repo: repo}
}

func (uc *CarServices) List(carID, groupID uint64) ([]domain.CarService, error) {
	return uc.repo.List(carID, groupID)
}

func (uc *CarServices) Create(body domain.CarServiceCreate) (*domain.CarService, error) {
	serviceID, err := uc.repo.Create(body)
	if err != nil {
		return nil, err
	}
	return &domain.CarService{
		ServiceID:    serviceID,
		Odo:          body.Odo,
		NextDistance: body.NextDistance,
		Dt:           body.Dt,
		Description:  body.Description,
		Price:        body.Price,
	}, nil
}

func (uc *CarServices) Update(body domain.CarServiceUpdate) error {
	return uc.repo.Update(body)
}

func (uc *CarServices) Delete(serviceID uint64) error {
	return uc.repo.Delete(serviceID)
}

func (uc *CarServices) CheckOwner(userID, serviceID uint64) error {
	ownerID, found, err := uc.repo.OwnerID(serviceID)
	return checkOwner(ownerID, found, err, userID)
}
