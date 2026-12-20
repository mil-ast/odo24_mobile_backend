package usecase

import (
	"log"
	"strings"

	"github.com/google/uuid"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

const (
	MaxLoginAttempts = 5
	maxLoginIP       = 30
	loginWindowSec   = 60 * 15
)

type Auth struct {
	users  UserRepository
	tokens TokenService
	hasher PasswordHasher
	codes  CodeStore
}

func NewAuth(users UserRepository, tokens TokenService, hasher PasswordHasher, codes CodeStore) *Auth {
	return &Auth{users: users, tokens: tokens, hasher: hasher, codes: codes}
}

func (uc *Auth) Authenticate(token string) (uint64, error) {
	userID, tokenUUID, err := uc.tokens.AccessIdentity(token)
	if err != nil {
		return 0, err
	}

	dbUUID, err := uc.users.TokenUUID(userID)
	if err != nil {
		return 0, err
	}
	if dbUUID != tokenUUID {
		return 0, domain.ErrUnauthorized
	}
	return userID, nil
}

func (uc *Auth) Login(email, password, ip string) (*domain.AuthResult, error) {
	email = normalizeEmail(email)
	if err := uc.limit("login_ip:"+ip, maxLoginIP, loginWindowSec); err != nil {
		return nil, err
	}

	attemptKey := email + "|" + ip
	attempts, err := uc.codes.GetLoginAttempts(attemptKey)
	if err != nil {
		return nil, err
	}
	if attempts >= MaxLoginAttempts {
		return nil, domain.ErrTooManyAttempts
	}

	user, err := uc.users.FindByLogin(email)
	if err != nil {
		return nil, err
	}
	if user == nil || user.UserID == 0 {
		_, _, _ = uc.hasher.Verify([]byte(password), dummySalt, dummyHash)
		return nil, uc.failLogin(attemptKey)
	}

	match, legacy, err := uc.hasher.Verify([]byte(password), user.Salt, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	if !match {
		return nil, uc.failLogin(attemptKey)
	}

	if legacy {
		salt, err := uc.hasher.GenerateSalt()
		if err != nil {
			return nil, err
		}
		hash, err := uc.hasher.Hash([]byte(password), salt)
		if err != nil {
			return nil, err
		}
		if err = uc.users.UpdatePassword(user.UserID, hash, salt); err != nil {
			return nil, err
		}
	}

	result, tokenUUID, err := uc.tokens.Issue(user.UserID)
	if err != nil {
		return nil, err
	}
	if err = uc.users.SaveSession(user.UserID, tokenUUID); err != nil {
		return nil, err
	}

	if err = uc.codes.ResetLoginAttempts(attemptKey); err != nil {
		log.Printf("reset login attempts: %v", err)
	}
	return result, nil
}

func (uc *Auth) failLogin(attemptKey string) error {
	attempts, err := uc.codes.IncrementLoginAttempts(attemptKey)
	if err != nil {
		return err
	}
	if attempts >= MaxLoginAttempts {
		return domain.ErrTooManyAttempts
	}
	return domain.ErrUnauthorized
}

func (uc *Auth) Refresh(accessToken, refreshToken string) (*domain.AuthResult, error) {
	userID, refreshUUID, err := uc.tokens.RefreshIdentity(accessToken, refreshToken)
	if err != nil {
		return nil, err
	}

	dbUUID, err := uc.users.TokenUUID(userID)
	if err != nil {
		return nil, err
	}
	if dbUUID != refreshUUID {
		return nil, domain.ErrUnauthorized
	}

	result, tokenUUID, err := uc.tokens.Issue(userID)
	if err != nil {
		return nil, err
	}
	if err = uc.users.UpdateTokenUUID(userID, tokenUUID); err != nil {
		return nil, err
	}
	return result, nil
}

func (uc *Auth) ChangePassword(userID uint64, currentPassword, newPassword string) error {
	hash, salt, err := uc.users.PasswordByID(userID)
	if err != nil {
		return err
	}

	match, _, err := uc.hasher.Verify([]byte(currentPassword), salt, hash)
	if err != nil {
		return err
	}
	if !match {
		return domain.ErrInvalidPassword
	}

	newSalt, err := uc.hasher.GenerateSalt()
	if err != nil {
		return err
	}
	newHash, err := uc.hasher.Hash([]byte(newPassword), newSalt)
	if err != nil {
		return err
	}

	return uc.users.UpdatePasswordAndToken(userID, newHash, newSalt, uuid.New().String())
}

func (uc *Auth) Logout(userID uint64) error {
	return uc.users.UpdateTokenUUID(userID, uuid.New().String())
}

func (uc *Auth) limit(key string, max int, expiration int32) error {
	n, err := uc.codes.Increment(key, expiration)
	if err != nil {
		return err
	}
	if n > max {
		return domain.ErrTooManyAttempts
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

var (
	dummySalt = make([]byte, 16)
	dummyHash = append([]byte{1}, make([]byte, 32)...)
)
