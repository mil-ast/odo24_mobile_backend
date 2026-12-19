package usecase

import "fmt"

type ServiceBookError struct {
	Step string
	Err  error
}

func (e *ServiceBookError) Error() string {
	return fmt.Sprintf("%s: %v", e.Step, e.Err)
}

func (e *ServiceBookError) Unwrap() error {
	return e.Err
}

type ServiceBook struct {
	cars     CarRepository
	groups   GroupRepository
	services CarServiceRepository
	builder  ServiceBookBuilder
}

func NewServiceBook(cars CarRepository, groups GroupRepository, services CarServiceRepository, builder ServiceBookBuilder) *ServiceBook {
	return &ServiceBook{cars: cars, groups: groups, services: services, builder: builder}
}

func (uc *ServiceBook) Build(userID, carID uint64) ([]byte, error) {
	carName, err := uc.cars.Name(carID)
	if err != nil {
		return nil, &ServiceBookError{Step: "car", Err: err}
	}

	groups, err := uc.groups.ListByUser(userID)
	if err != nil {
		return nil, &ServiceBookError{Step: "groups", Err: err}
	}

	services, err := uc.services.ListByCar(carID)
	if err != nil {
		return nil, &ServiceBookError{Step: "services", Err: err}
	}

	pdfBytes, err := uc.builder.Build(carName, groups, services)
	if err != nil {
		return nil, &ServiceBookError{Step: "build", Err: err}
	}
	return pdfBytes, nil
}
