package postgres

import (
	"database/sql"
	"encoding/json"

	"github.com/mil-ast/odo24_mobile_backend/domain"
)

type Cars struct {
	db *sql.DB
}

func NewCars(db *sql.DB) *Cars {
	return &Cars{db: db}
}

func (s *Cars) ListByUser(userID uint64) ([]domain.Car, error) {
	rows, err := s.db.Query(`SELECT 
		c.car_id, 
		c."name", 
		c.odo, 
		c.avatar,
		COALESCE(cnt.services_total, 0) AS services_total,
		ext.car_ext_data
		FROM service_book.car c
		LEFT JOIN (
			SELECT s.car_id, count(*) AS services_total
			FROM service_book.services s
			GROUP BY s.car_id
		) cnt ON cnt.car_id = c.car_id
		LEFT JOIN (
			SELECT 
				g.car_id,
				jsonb_agg(
					jsonb_build_object(
						'odo', g.odo,
						'next_odo', g.next_distance,
						'group_name', COALESCE(sg."name", 'Group ' || g.group_id::text)
					) ORDER BY g.group_id
				) AS car_ext_data
			FROM (
				SELECT DISTINCT ON (s.car_id, s.group_id)
					s.car_id, s.group_id, s.odo, s.next_distance
				FROM service_book.services s
				ORDER BY s.car_id, s.group_id, s.odo DESC
			) g
			LEFT JOIN service_book.service_groups sg ON sg.group_id = g.group_id
			WHERE g.next_distance IS NOT NULL
			GROUP BY g.car_id
		) ext ON ext.car_id = c.car_id
		WHERE c.user_id = $1
		ORDER BY c.car_id`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var cars []domain.Car
	for rows.Next() {
		var car domain.Car
		var rawExt []byte
		if err := rows.Scan(&car.CarID, &car.Name, &car.Odo, &car.Avatar, &car.ServicesTotal, &rawExt); err != nil {
			return nil, err
		}
		if len(rawExt) > 0 {
			if err := json.Unmarshal(rawExt, &car.CarExtData); err != nil {
				return nil, err
			}
		}
		cars = append(cars, car)
	}
	return cars, rows.Err()
}

func (s *Cars) Create(userID uint64, car domain.CarCreate) (uint64, error) {
	var carID uint64
	err := s.db.QueryRow(`INSERT INTO service_book.car (user_id,"name",odo,avatar) VALUES ($1,$2,$3,$4) RETURNING car_id`, userID, car.Name, car.Odo, car.Avatar).Scan(&carID)
	return carID, err
}

func (s *Cars) Name(carID uint64) (string, error) {
	var name string
	err := s.db.QueryRow(`SELECT c."name" FROM service_book.car c WHERE c.car_id=$1`, carID).Scan(&name)
	return name, err
}

func (s *Cars) Update(car domain.Car) error {
	_, err := s.db.Exec(`UPDATE service_book.car SET "name"=$1,odo=$2,avatar=$3 WHERE car_id=$4`, car.Name, car.Odo, car.Avatar, car.CarID)
	return err
}

func (s *Cars) UpdateODO(carID uint64, odo uint32) error {
	_, err := s.db.Exec(`UPDATE service_book.car SET odo=$1 WHERE car_id=$2`, odo, carID)
	return err
}

func (s *Cars) Delete(carID uint64) error {
	_, err := s.db.Exec(`DELETE FROM service_book.car WHERE car_id=$1`, carID)
	return err
}

func (s *Cars) OwnerID(carID uint64) (uint64, bool, error) {
	return scanOwner(s.db.QueryRow("SELECT user_id FROM service_book.car WHERE car_id=$1", carID))
}
