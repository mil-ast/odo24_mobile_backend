package usecase

import (
	"sync"
	"time"

	"github.com/mil-ast/odo24_mobile_backend/domain"
)

const versionCacheTTL = time.Hour

type AppVersion struct {
	reader VersionReader

	mu             sync.Mutex
	cached         *domain.AppVersion
	cacheExpiresAt time.Time
}

func NewAppVersion(reader VersionReader) *AppVersion {
	return &AppVersion{reader: reader}
}

func (uc *AppVersion) Current() (domain.AppVersion, error) {
	uc.mu.Lock()
	defer uc.mu.Unlock()

	if uc.cached != nil && time.Now().Before(uc.cacheExpiresAt) {
		return *uc.cached, nil
	}

	version, err := uc.reader.Read()
	if err != nil {
		return domain.AppVersion{}, err
	}

	uc.cached = &version
	uc.cacheExpiresAt = time.Now().Add(versionCacheTTL)
	return version, nil
}
