package usecase

import (
	"sort"

	"github.com/google/uuid"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

type PublicCarCard struct {
	cars     CarRepository
	groups   GroupRepository
	services CarServiceRepository
}

func NewPublicCarCard(cars CarRepository, groups GroupRepository, services CarServiceRepository) *PublicCarCard {
	return &PublicCarCard{cars: cars, groups: groups, services: services}
}

func (uc *PublicCarCard) Get(token string) (*domain.PublicCarCard, error) {
	if _, err := uuid.Parse(token); err != nil {
		return nil, domain.ErrNotFound
	}

	car, found, err := uc.cars.FindByPublicToken(token)
	if err != nil {
		return nil, err
	}
	if !found || !car.PublicEnabled {
		return nil, domain.ErrNotFound
	}

	groups, err := uc.groups.ListByUser(car.UserID)
	if err != nil {
		return nil, err
	}

	services, err := uc.services.ListCardByCar(car.CarID)
	if err != nil {
		return nil, err
	}

	return buildPublicCarCard(car, groups, services), nil
}

func buildPublicCarCard(car *domain.CarPublicAccess, groups []domain.Group, services []domain.CarServiceCardRow) *domain.PublicCarCard {
	servicesByGroup := make(map[uint64][]domain.PublicCarCardService, len(groups))
	for _, service := range services {
		servicesByGroup[service.GroupID] = append(servicesByGroup[service.GroupID], domain.PublicCarCardService{
			Dt:           service.Dt,
			Odo:          service.Odo,
			NextDistance: service.NextDistance,
			Price:        service.Price,
			Description:  service.Description,
		})
	}

	sorted := make([]domain.Group, len(groups))
	copy(sorted, groups)
	sort.SliceStable(sorted, func(i, j int) bool {
		if sorted[i].Sort == sorted[j].Sort {
			return sorted[i].GroupID < sorted[j].GroupID
		}
		return sorted[i].Sort < sorted[j].Sort
	})

	cardGroups := make([]domain.PublicCarCardGroup, 0, len(sorted))
	for _, group := range sorted {
		groupServices := servicesByGroup[group.GroupID]
		if groupServices == nil {
			groupServices = []domain.PublicCarCardService{}
		}
		cardGroups = append(cardGroups, domain.PublicCarCardGroup{
			Name:     group.Name,
			Sort:     group.Sort,
			Services: groupServices,
		})
	}

	return &domain.PublicCarCard{
		Name:   car.Name,
		Odo:    car.Odo,
		Avatar: car.Avatar,
		Groups: cardGroups,
	}
}
