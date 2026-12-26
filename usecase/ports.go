package usecase

import "github.com/mil-ast/odo24_mobile_backend/domain"

type CarRepository interface {
	ListByUser(userID uint64) ([]domain.Car, error)
	Create(userID uint64, car domain.CarCreate) (uint64, error)
	Name(carID uint64) (string, error)
	Update(car domain.Car) error
	UpdateODO(carID uint64, odo uint32) error
	Delete(carID uint64) error
	OwnerID(carID uint64) (uint64, bool, error)
	SetPublic(carID uint64, enabled bool, tokenIfMissing string) (*domain.CarPublicState, error)
	FindByPublicToken(token string) (*domain.CarPublicAccess, bool, error)
}

type GroupRepository interface {
	ListByUser(userID uint64) ([]domain.Group, error)
	ServiceHints(carID uint64) ([]domain.GroupServiceHint, error)
	Create(userID uint64, name string) (*domain.Group, error)
	Update(group domain.Group) error
	UpdateSort(userID uint64, groupIDs []int64) error
	Delete(groupID uint64) error
	OwnerID(groupID uint64) (uint64, bool, error)
}

type CarServiceRepository interface {
	List(carID, groupID uint64) ([]domain.CarService, error)
	ListByCar(carID uint64) ([]domain.CarServiceRow, error)
	ListCardByCar(carID uint64) ([]domain.CarServiceCardRow, error)
	Create(body domain.CarServiceCreate) (uint64, error)
	Update(body domain.CarServiceUpdate) error
	Delete(serviceID uint64) error
	OwnerID(serviceID uint64) (uint64, bool, error)
}

type UserRepository interface {
	FindByLogin(login string) (*domain.UserCredentials, error)
	PasswordByID(userID uint64) (hash, salt []byte, err error)
	UpdatePassword(userID uint64, hash, salt []byte) error
	UpdatePasswordAndToken(userID uint64, hash, salt []byte, tokenUUID string) error
	SaveSession(userID uint64, tokenUUID string) error
	UpdateTokenUUID(userID uint64, tokenUUID string) error
	TokenUUID(userID uint64) (string, error)
	LoginExists(login string) (bool, error)
	Create(login string, hash, salt []byte) error
	ResetPasswordByLogin(login string, hash, salt []byte, tokenUUID string) error
}

type CodeStore interface {
	GetCode(email string) (code uint32, found bool, err error)
	AddCode(email string, code uint32) error
	DeleteCode(email string) error
	GetAttempts(email string) (int, error)
	IncrementAttempts(email string) (int, error)
	GetLoginAttempts(login string) (int, error)
	IncrementLoginAttempts(login string) (int, error)
	ResetLoginAttempts(login string) error
	Increment(key string, expirationSeconds int32) (int, error)
}

type Mailer interface {
	SendConfirmEmail(to string, code uint32) error
	SendRepairCode(to string, code uint32) error
}

type TokenService interface {
	Issue(userID uint64) (*domain.AuthResult, string, error)
	AccessIdentity(token string) (userID uint64, uuid string, err error)
	RefreshIdentity(accessToken, refreshToken string) (userID uint64, uuid string, err error)
}

type PasswordHasher interface {
	GenerateSalt() ([]byte, error)
	Hash(password, salt []byte) ([]byte, error)
	Verify(password, salt, stored []byte) (match bool, legacy bool, err error)
}

type ServiceBookBuilder interface {
	Build(carName string, groups []domain.Group, services []domain.CarServiceRow) ([]byte, error)
}

type VersionReader interface {
	Read() (domain.AppVersion, error)
}
