package usecase

import "github.com/mil-ast/odo24_mobile_backend/domain"

func checkOwner(ownerID uint64, found bool, err error, userID uint64) error {
	if err != nil {
		return err
	}
	if !found || ownerID != userID {
		return domain.ErrNoPermission
	}
	return nil
}
