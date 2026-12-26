package usecase

import (
	"errors"
	"testing"

	"github.com/mil-ast/odo24_mobile_backend/domain"
)

func TestBuildPublicCarCardSortsGroupsAndKeepsEmptyServices(t *testing.T) {
	odo := uint32(120000)
	price := uint32(4500)
	next := uint32(8000)
	desc := "oil"

	card := buildPublicCarCard(
		&domain.CarPublicAccess{Name: "Camry", Odo: 121000, Avatar: true, PublicEnabled: true},
		[]domain.Group{
			{GroupID: 2, Name: "Фильтр", Sort: 2},
			{GroupID: 1, Name: "Масло", Sort: 1},
		},
		[]domain.CarServiceCardRow{
			{GroupID: 1, Dt: "2026-01-15", Odo: &odo, NextDistance: &next, Price: &price, Description: &desc},
		},
	)

	if card.Name != "Camry" || card.Odo != 121000 || !card.Avatar {
		t.Fatalf("unexpected car fields: %+v", card)
	}
	if len(card.Groups) != 2 {
		t.Fatalf("groups = %d, want 2", len(card.Groups))
	}
	if card.Groups[0].Name != "Масло" || card.Groups[1].Name != "Фильтр" {
		t.Fatalf("group order = %#v", card.Groups)
	}
	if len(card.Groups[0].Services) != 1 {
		t.Fatalf("oil services = %d, want 1", len(card.Groups[0].Services))
	}
	if card.Groups[1].Services == nil || len(card.Groups[1].Services) != 0 {
		t.Fatalf("empty group services = %#v, want empty slice", card.Groups[1].Services)
	}
}

func TestPublicCarCardGetHidesDisabledAndUnknownTokens(t *testing.T) {
	uc := NewPublicCarCard(
		stubCars{found: true, car: &domain.CarPublicAccess{PublicEnabled: false}},
		stubGroups{},
		stubServices{},
	)

	if _, err := uc.Get("not-a-uuid"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("invalid token err = %v, want ErrNotFound", err)
	}
	if _, err := uc.Get("550e8400-e29b-41d4-a716-446655440000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("disabled card err = %v, want ErrNotFound", err)
	}

	uc = NewPublicCarCard(stubCars{found: false}, stubGroups{}, stubServices{})
	if _, err := uc.Get("550e8400-e29b-41d4-a716-446655440000"); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("unknown token err = %v, want ErrNotFound", err)
	}
}

type stubCars struct {
	found bool
	car   *domain.CarPublicAccess
}

func (s stubCars) ListByUser(uint64) ([]domain.Car, error) { return nil, nil }
func (s stubCars) Create(uint64, domain.CarCreate) (uint64, error) {
	return 0, nil
}
func (s stubCars) Name(uint64) (string, error)          { return "", nil }
func (s stubCars) Update(domain.Car) error              { return nil }
func (s stubCars) UpdateODO(uint64, uint32) error       { return nil }
func (s stubCars) Delete(uint64) error                  { return nil }
func (s stubCars) OwnerID(uint64) (uint64, bool, error) { return 0, false, nil }
func (s stubCars) SetPublic(uint64, bool, string) (*domain.CarPublicState, error) {
	return nil, nil
}
func (s stubCars) FindByPublicToken(string) (*domain.CarPublicAccess, bool, error) {
	return s.car, s.found, nil
}

type stubGroups struct{}

func (stubGroups) ListByUser(uint64) ([]domain.Group, error) { return nil, nil }
func (stubGroups) ServiceHints(uint64) ([]domain.GroupServiceHint, error) {
	return nil, nil
}
func (stubGroups) Create(uint64, string) (*domain.Group, error) { return nil, nil }
func (stubGroups) Update(domain.Group) error                    { return nil }
func (stubGroups) UpdateSort(uint64, []int64) error             { return nil }
func (stubGroups) Delete(uint64) error                          { return nil }
func (stubGroups) OwnerID(uint64) (uint64, bool, error)         { return 0, false, nil }

type stubServices struct{}

func (stubServices) List(uint64, uint64) ([]domain.CarService, error) { return nil, nil }
func (stubServices) ListByCar(uint64) ([]domain.CarServiceRow, error) { return nil, nil }
func (stubServices) ListCardByCar(uint64) ([]domain.CarServiceCardRow, error) {
	return nil, nil
}
func (stubServices) Create(domain.CarServiceCreate) (uint64, error) { return 0, nil }
func (stubServices) Update(domain.CarServiceUpdate) error           { return nil }
func (stubServices) Delete(uint64) error                            { return nil }
func (stubServices) OwnerID(uint64) (uint64, bool, error)           { return 0, false, nil }
