package usecase

import (
	"github.com/google/uuid"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

type Cars struct {
	repo CarRepository
}

func NewCars(repo CarRepository) *Cars {
	return &Cars{repo: repo}
}

func (uc *Cars) List(userID uint64) ([]domain.Car, error) {
	return uc.repo.ListByUser(userID)
}

func (uc *Cars) ListV2(userID uint64) ([]domain.CarV2, error) {
	cars, err := uc.repo.ListByUser(userID)
	if err != nil {
		return nil, err
	}

	result := make([]domain.CarV2, len(cars))
	for i, car := range cars {
		item := domain.CarV2{
			CarID:         car.CarID,
			Name:          car.Name,
			Odo:           car.Odo,
			Avatar:        car.Avatar,
			PublicEnabled: car.PublicEnabled,
			PublicToken:   car.PublicToken,
			ServicesTotal: car.ServicesTotal,
		}
		for _, ext := range car.CarExtData {
			nextServiceOdo := uint64(ext.ServiceOdo) + uint64(ext.NextOdo)
			item.CarExtData = append(item.CarExtData, domain.CarExtDataV2{
				ServiceOdo:     ext.ServiceOdo,
				LeftOdo:        leftOdo(nextServiceOdo, car.Odo),
				NextServiceOdo: nextServiceOdo,
				GroupName:      ext.GroupName,
			})
		}
		result[i] = item
	}
	return result, nil
}

func (uc *Cars) Create(userID uint64, car domain.CarCreate) (*domain.Car, error) {
	carID, err := uc.repo.Create(userID, car)
	if err != nil {
		return nil, err
	}
	return &domain.Car{
		CarID:  carID,
		Name:   car.Name,
		Odo:    car.Odo,
		Avatar: car.Avatar,
	}, nil
}

func (uc *Cars) Update(car domain.Car) error {
	return uc.repo.Update(car)
}

func (uc *Cars) UpdateODO(carID uint64, odo uint32) error {
	return uc.repo.UpdateODO(carID, odo)
}

func (uc *Cars) Delete(carID uint64) error {
	return uc.repo.Delete(carID)
}

func (uc *Cars) SetPublic(carID uint64, enabled bool) (*domain.CarPublicState, error) {
	tokenIfMissing := ""
	if enabled {
		tokenIfMissing = uuid.New().String()
	}
	return uc.repo.SetPublic(carID, enabled, tokenIfMissing)
}

func (uc *Cars) CheckOwner(carID, userID uint64) error {
	ownerID, found, err := uc.repo.OwnerID(carID)
	return checkOwner(ownerID, found, err, userID)
}

func leftOdo(nextServiceOdo uint64, carOdo uint32) uint32 {
	remaining := min(max(int64(nextServiceOdo)-int64(carOdo), 0), int64(^uint32(0)))
	return uint32(remaining)
}
