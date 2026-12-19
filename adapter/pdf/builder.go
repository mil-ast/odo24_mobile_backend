package pdf

import "github.com/mil-ast/odo24_mobile_backend/domain"

type Builder struct{}

func (Builder) Build(carName string, groups []domain.Group, services []domain.CarServiceRow) ([]byte, error) {
	return BuildServiceBook(carName, groups, services)
}
