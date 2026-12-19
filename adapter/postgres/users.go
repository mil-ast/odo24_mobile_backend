package postgres

import (
	"database/sql"
	"errors"

	"github.com/lib/pq"
	"github.com/lib/pq/pqerror"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

type Users struct {
	db *sql.DB
}

func NewUsers(db *sql.DB) *Users {
	return &Users{db: db}
}

func (s *Users) FindByLogin(login string) (*domain.UserCredentials, error) {
	var user domain.UserCredentials
	err := s.db.QueryRow("select u.user_id,u.password_hash,u.salt from profiles.users u where lower(u.login)=$1", login).Scan(&user.UserID, &user.PasswordHash, &user.Salt)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (s *Users) PasswordByID(userID uint64) ([]byte, []byte, error) {
	var hash, salt []byte
	err := s.db.QueryRow("select u.password_hash,u.salt from profiles.users u where u.user_id=$1", userID).Scan(&hash, &salt)
	return hash, salt, err
}

func (s *Users) UpdatePassword(userID uint64, hash, salt []byte) error {
	_, err := s.db.Exec("update profiles.users set password_hash=$1,salt=$2 where user_id=$3", hash, salt, userID)
	return err
}

func (s *Users) UpdatePasswordAndToken(userID uint64, hash, salt []byte, tokenUUID string) error {
	_, err := s.db.Exec("update profiles.users set password_hash=$1,salt=$2,token_uuid=$3 where user_id=$4", hash, salt, tokenUUID, userID)
	return err
}

func (s *Users) SaveSession(userID uint64, tokenUUID string) error {
	_, err := s.db.Exec("update profiles.users set token_uuid=$1,last_login_dt=now() where user_id=$2", tokenUUID, userID)
	return err
}

func (s *Users) UpdateTokenUUID(userID uint64, tokenUUID string) error {
	_, err := s.db.Exec("update profiles.users set token_uuid=$1 where user_id=$2", tokenUUID, userID)
	return err
}

func (s *Users) TokenUUID(userID uint64) (string, error) {
	var tokenUUID string
	err := s.db.QueryRow("select u.token_uuid from profiles.users u where u.user_id=$1", userID).Scan(&tokenUUID)
	return tokenUUID, err
}

func (s *Users) LoginExists(login string) (bool, error) {
	var exists bool
	err := s.db.QueryRow("SELECT EXISTS(SELECT 1 from profiles.users u WHERE lower(u.login)=$1)", login).Scan(&exists)
	return exists, err
}

func (s *Users) Create(login string, hash, salt []byte) error {
	_, err := s.db.Exec(`INSERT INTO profiles.users (login,password_hash,oauth,last_login_dt,salt) VALUES($1,$2,$3,now()::timestamp without time zone,$4)`, login, hash, false, salt)
	if pq.As(err, pqerror.UniqueViolation) != nil {
		return domain.ErrLoginAlreadyExists
	}
	return err
}

func (s *Users) ResetPasswordByLogin(login string, hash, salt []byte, tokenUUID string) error {
	_, err := s.db.Exec("UPDATE profiles.users SET password_hash=$1,salt=$2,token_uuid=$3 WHERE lower(login)=$4", hash, salt, tokenUUID, login)
	return err
}

func scanOwner(row *sql.Row) (uint64, bool, error) {
	var ownerID uint64
	err := row.Scan(&ownerID)
	if errors.Is(err, sql.ErrNoRows) {
		return 0, false, nil
	}
	if err != nil {
		return 0, false, err
	}
	return ownerID, true, nil
}
