package postgres

import (
	"database/sql"

	"github.com/mil-ast/odo24_mobile_backend/domain"
)

type CarServices struct {
	db *sql.DB
}

func NewCarServices(db *sql.DB) *CarServices {
	return &CarServices{db: db}
}

func (s *CarServices) List(carID, groupID uint64) ([]domain.CarService, error) {
	rows, err := s.db.Query(`SELECT s.service_id,s.odo,s.next_distance,s.dt,s.description,s.price FROM service_book.services s WHERE s.car_id=$1 AND s.group_id=$2`, carID, groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.CarService
	for rows.Next() {
		var model domain.CarService
		if err := rows.Scan(&model.ServiceID, &model.Odo, &model.NextDistance, &model.Dt, &model.Description, &model.Price); err != nil {
			return nil, err
		}
		result = append(result, model)
	}
	return result, rows.Err()
}

func (s *CarServices) ListByCar(carID uint64) ([]domain.CarServiceRow, error) {
	rows, err := s.db.Query(`SELECT s.service_id,s.group_id,s.dt,s.odo,s.price,s.description FROM service_book.services s WHERE s.car_id=$1 ORDER BY s.dt,s.service_id`, carID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.CarServiceRow
	for rows.Next() {
		var model domain.CarServiceRow
		if err := rows.Scan(&model.ServiceID, &model.GroupID, &model.Dt, &model.Odo, &model.Price, &model.Description); err != nil {
			return nil, err
		}
		result = append(result, model)
	}
	return result, rows.Err()
}

func (s *CarServices) ListCardByCar(carID uint64) ([]domain.CarServiceCardRow, error) {
	rows, err := s.db.Query(`SELECT s.group_id,s.dt,s.odo,s.next_distance,s.price,s.description FROM service_book.services s WHERE s.car_id=$1 ORDER BY s.dt,s.service_id`, carID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var result []domain.CarServiceCardRow
	for rows.Next() {
		var model domain.CarServiceCardRow
		if err := rows.Scan(&model.GroupID, &model.Dt, &model.Odo, &model.NextDistance, &model.Price, &model.Description); err != nil {
			return nil, err
		}
		result = append(result, model)
	}
	return result, rows.Err()
}

func (s *CarServices) Create(body domain.CarServiceCreate) (uint64, error) {
	var serviceID uint64
	err := s.db.QueryRow(`INSERT INTO service_book.services (car_id,group_id,odo,next_distance,dt,description,price) VALUES ($1,$2,$3,$4,$5,$6,$7) RETURNING service_id`,
		body.CarID, body.GroupID, body.Odo, body.NextDistance, body.Dt, body.Description, body.Price).Scan(&serviceID)
	return serviceID, err
}

func (s *CarServices) Update(body domain.CarServiceUpdate) error {
	_, err := s.db.Exec(`UPDATE service_book.services SET odo=$1,next_distance=$2,dt=$3,description=$4,price=$5 WHERE service_id=$6`,
		body.Odo, body.NextDistance, body.Dt, body.Description, body.Price, body.ServiceID)
	return err
}

func (s *CarServices) Delete(serviceID uint64) error {
	_, err := s.db.Exec(`DELETE FROM service_book.services WHERE service_id=$1`, serviceID)
	return err
}

func (s *CarServices) OwnerID(serviceID uint64) (uint64, bool, error) {
	return scanOwner(s.db.QueryRow("SELECT c.user_id FROM service_book.services s INNER JOIN service_book.car c ON c.car_id=s.car_id WHERE s.service_id=$1", serviceID))
}
