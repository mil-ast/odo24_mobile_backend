package postgres

import (
	"database/sql"

	"github.com/lib/pq"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

type Groups struct {
	db *sql.DB
}

func NewGroups(db *sql.DB) *Groups {
	return &Groups{db: db}
}

func (s *Groups) ListByUser(userID uint64) ([]domain.Group, error) {
	rows, err := s.db.Query(`SELECT g.group_id,g."name",g.sort FROM service_book.service_groups g WHERE g.user_id=$1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var groups []domain.Group
	for rows.Next() {
		var group domain.Group
		if err := rows.Scan(&group.GroupID, &group.Name, &group.Sort); err != nil {
			return nil, err
		}
		groups = append(groups, group)
	}
	return groups, rows.Err()
}

func (s *Groups) ServiceHints(carID uint64) ([]domain.GroupServiceHint, error) {
	rows, err := s.db.Query(`SELECT g.group_id, g.odo, g.next_distance, c.odo
		FROM (
			SELECT DISTINCT ON (s.group_id) s.group_id, s.odo, s.next_distance
			FROM service_book.services s
			WHERE s.car_id = $1 AND s.odo IS NOT NULL
			ORDER BY s.group_id, s.odo DESC, s.dt DESC, s.service_id DESC
		) g
		CROSS JOIN service_book.car c
		WHERE g.next_distance IS NOT NULL AND c.car_id = $1`, carID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var hints []domain.GroupServiceHint
	for rows.Next() {
		var hint domain.GroupServiceHint
		if err := rows.Scan(&hint.GroupID, &hint.ServiceOdo, &hint.NextDistance, &hint.CarOdo); err != nil {
			return nil, err
		}
		hints = append(hints, hint)
	}
	return hints, rows.Err()
}

func (s *Groups) Create(userID uint64, name string) (*domain.Group, error) {
	var sort uint32
	err := s.db.QueryRow(`SELECT COALESCE(MAX(sg.sort), 0) FROM service_book.service_groups sg WHERE sg.user_id=$1`, userID).Scan(&sort)
	if err != nil {
		return nil, err
	}
	sort++

	var groupID uint64
	err = s.db.QueryRow(`INSERT INTO service_book.service_groups (user_id,"name",sort) VALUES ($1,$2,$3) RETURNING group_id`, userID, name, sort).Scan(&groupID)
	if err != nil {
		return nil, err
	}
	return &domain.Group{GroupID: groupID, Name: name, Sort: sort}, nil
}

func (s *Groups) Update(group domain.Group) error {
	_, err := s.db.Exec(`UPDATE service_book.service_groups SET "name"=$1 WHERE group_id=$2`, group.Name, group.GroupID)
	return err
}

func (s *Groups) UpdateSort(userID uint64, groupIDs []int64) error {
	if len(groupIDs) == 0 {
		return nil
	}
	_, err := s.db.Exec(`UPDATE service_book.service_groups SET sort = s.idx
		FROM (SELECT * FROM unnest($2::int8[]) WITH ORDINALITY AS t(id, idx)) s
		WHERE user_id = $1 AND group_id = s.id`, userID, pq.Array(groupIDs))
	return err
}

func (s *Groups) Delete(groupID uint64) error {
	_, err := s.db.Exec(`DELETE FROM service_book.service_groups WHERE group_id=$1`, groupID)
	return err
}

func (s *Groups) OwnerID(groupID uint64) (uint64, bool, error) {
	return scanOwner(s.db.QueryRow("SELECT user_id FROM service_book.service_groups c WHERE group_id=$1", groupID))
}
