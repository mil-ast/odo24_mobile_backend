package usecase

import "github.com/mil-ast/odo24_mobile_backend/domain"

type Groups struct {
	repo GroupRepository
}

func NewGroups(repo GroupRepository) *Groups {
	return &Groups{repo: repo}
}

func (uc *Groups) ListByUser(userID uint64) ([]domain.Group, error) {
	return uc.repo.ListByUser(userID)
}

func (uc *Groups) ListByCar(userID, carID uint64) ([]domain.Group, error) {
	groups, err := uc.repo.ListByUser(userID)
	if err != nil {
		return nil, err
	}
	if len(groups) == 0 {
		return groups, nil
	}

	hints, err := uc.repo.ServiceHints(carID)
	if err != nil {
		return nil, err
	}

	leftByGroup := make(map[uint64]uint32, len(hints))
	serviceOdoByGroup := make(map[uint64]uint32, len(hints))
	for _, hint := range hints {
		leftByGroup[hint.GroupID] = leftOdo(hint.ServiceOdo, hint.NextDistance, hint.CarOdo)
		serviceOdoByGroup[hint.GroupID] = hint.ServiceOdo
	}

	for i := range groups {
		if left, ok := leftByGroup[groups[i].GroupID]; ok {
			groups[i].GroupExtData = &domain.GroupExtData{
				LeftOdo:    left,
				ServiceOdo: serviceOdoByGroup[groups[i].GroupID],
			}
		}
	}
	return groups, nil
}

func (uc *Groups) Create(userID uint64, name string) (*domain.Group, error) {
	return uc.repo.Create(userID, name)
}

func (uc *Groups) Update(group domain.Group) error {
	return uc.repo.Update(group)
}

func (uc *Groups) UpdateSort(userID uint64, groupIDs []int64) error {
	return uc.repo.UpdateSort(userID, groupIDs)
}

func (uc *Groups) Delete(groupID uint64) error {
	return uc.repo.Delete(groupID)
}

func (uc *Groups) CheckOwner(groupID, userID uint64) error {
	ownerID, found, err := uc.repo.OwnerID(groupID)
	return checkOwner(ownerID, found, err, userID)
}
