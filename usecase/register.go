package usecase

import (
	"crypto/rand"
	"log"
	"math/big"

	"github.com/google/uuid"
	"github.com/mil-ast/odo24_mobile_backend/domain"
)

const (
	maxMailIP     = 8
	mailWindowSec = 60 * 60
	maxConfirmIP  = 20
)

const MaxConfirmCodeAttempts = 5

type Register struct {
	users  UserRepository
	codes  CodeStore
	mailer Mailer
	hasher PasswordHasher
}

func NewRegister(users UserRepository, codes CodeStore, mailer Mailer, hasher PasswordHasher) *Register {
	return &Register{users: users, codes: codes, mailer: mailer, hasher: hasher}
}

func (uc *Register) SendEmailCode(email, ip string) error {
	email = normalizeEmail(email)
	if err := uc.limitMail(ip); err != nil {
		return err
	}

	_, found, err := uc.codes.GetCode(email)
	if err != nil {
		return err
	}
	if found {
		log.Printf("SendEmailCodeConfirmation code is exists")
		return nil
	}

	code, err := generateConfirmationCode()
	if err != nil {
		return err
	}
	if err = uc.codes.AddCode(email, code); err != nil {
		return err
	}
	return uc.mailer.SendConfirmEmail(email, code)
}

func (uc *Register) SendRecoveryCode(email, ip string) error {
	email = normalizeEmail(email)
	if err := uc.limitMail(ip); err != nil {
		return err
	}

	_, found, err := uc.codes.GetCode(email)
	if err != nil {
		return err
	}
	if found {
		return domain.ErrCodeAlreadySent
	}

	exists, err := uc.users.LoginExists(email)
	if err != nil {
		return err
	}
	if !exists {
		return nil
	}

	code, err := generateConfirmationCode()
	if err != nil {
		return err
	}
	if err = uc.codes.AddCode(email, code); err != nil {
		return err
	}
	return uc.mailer.SendRepairCode(email, code)
}

func (uc *Register) RegisterByEmail(email string, code uint32, password, ip string) error {
	email = normalizeEmail(email)
	if err := uc.limitConfirm(ip); err != nil {
		return err
	}
	if err := uc.confirmCode(email, code); err != nil {
		return err
	}

	salt, hash, err := uc.hashPassword(password)
	if err != nil {
		return err
	}

	exists, err := uc.users.LoginExists(email)
	if err != nil {
		return err
	}
	if exists {
		return domain.ErrLoginAlreadyExists
	}

	if err = uc.users.Create(email, hash, salt); err != nil {
		return err
	}

	uc.deleteCode(email)
	return nil
}

func (uc *Register) RecoverPassword(email string, code uint32, password, ip string) error {
	email = normalizeEmail(email)
	if err := uc.limitConfirm(ip); err != nil {
		return err
	}
	if err := uc.confirmCode(email, code); err != nil {
		return err
	}

	salt, hash, err := uc.hashPassword(password)
	if err != nil {
		return err
	}

	if err = uc.users.ResetPasswordByLogin(email, hash, salt, uuid.New().String()); err != nil {
		return err
	}

	uc.deleteCode(email)
	return nil
}

func (uc *Register) limitMail(ip string) error {
	return uc.limit("mail_ip:"+ip, maxMailIP, mailWindowSec)
}

func (uc *Register) limitConfirm(ip string) error {
	return uc.limit("confirm_ip:"+ip, maxConfirmIP, loginWindowSec)
}

func (uc *Register) limit(key string, max int, expiration int32) error {
	n, err := uc.codes.Increment(key, expiration)
	if err != nil {
		return err
	}
	if n > max {
		return domain.ErrTooManyAttempts
	}
	return nil
}

func (uc *Register) deleteCode(email string) {
	var err error
	for i := 0; i < 3; i++ {
		err = uc.codes.DeleteCode(email)
		if err == nil {
			return
		}
	}
	log.Printf("delete confirmation code: %v", err)
}

func (uc *Register) confirmCode(email string, code uint32) error {
	stored, found, err := uc.codes.GetCode(email)
	if err != nil {
		return err
	}
	if !found {
		log.Println("confirmation code is empty")
		return domain.ErrCodeDoesNotMatch
	}

	attempts, err := uc.codes.GetAttempts(email)
	if err != nil {
		return err
	}
	if attempts >= MaxConfirmCodeAttempts {
		_ = uc.codes.DeleteCode(email)
		return domain.ErrCodeTooManyAttempts
	}

	if code != stored {
		attempts, err = uc.codes.IncrementAttempts(email)
		if err != nil {
			return err
		}
		if attempts >= MaxConfirmCodeAttempts {
			_ = uc.codes.DeleteCode(email)
		}
		return domain.ErrCodeDoesNotMatch
	}
	return nil
}

func (uc *Register) hashPassword(password string) ([]byte, []byte, error) {
	salt, err := uc.hasher.GenerateSalt()
	if err != nil {
		return nil, nil, err
	}
	hash, err := uc.hasher.Hash([]byte(password), salt)
	if err != nil {
		return nil, nil, err
	}
	return salt, hash, nil
}

func generateConfirmationCode() (uint32, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(900000))
	if err != nil {
		return 0, err
	}
	return uint32(n.Int64()) + 100000, nil
}
