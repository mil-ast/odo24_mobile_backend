package cache

import (
	"encoding/binary"
	"errors"
	"strconv"
	"strings"
	"sync"

	"github.com/bradfitz/gomemcache/memcache"
)

const confirmCodeExpiration = 60 * 10
const loginAttemptExpiration = 60 * 15

type Store struct {
	addr string

	mu     sync.Mutex
	client *memcache.Client
}

func New(addr string) *Store {
	return &Store{addr: addr}
}

func (s *Store) clientOrNew() *memcache.Client {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.client == nil {
		s.client = memcache.New(s.addr)
	}
	return s.client
}

func (s *Store) reset() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.client = memcache.New(s.addr)
}

func (s *Store) withClient(fn func(*memcache.Client) error) error {
	var last error
	for i := 0; i < 2; i++ {
		last = fn(s.clientOrNew())
		if last == nil {
			return nil
		}
		if errors.Is(last, memcache.ErrNoServers) || errors.Is(last, memcache.ErrServerError) {
			s.reset()
			continue
		}
		return last
	}
	return last
}

func canonicalEmail(address string) string {
	return strings.ToLower(strings.TrimSpace(address))
}

func emailCacheKey(address string) string {
	return "confirm_code:" + canonicalEmail(address)
}

func confirmAttemptsKey(address string) string {
	return "confirm_attempts:" + canonicalEmail(address)
}

func loginAttemptKey(login string) string {
	return "login_attempts:" + canonicalEmail(login)
}

func (s *Store) AddCode(email string, code uint32) error {
	rawCode := make([]byte, 4)
	binary.LittleEndian.PutUint32(rawCode, code)

	err := s.withClient(func(c *memcache.Client) error {
		return c.Add(&memcache.Item{
			Key:        emailCacheKey(email),
			Value:      rawCode,
			Expiration: confirmCodeExpiration,
		})
	})
	if err != nil {
		return err
	}
	return s.deleteCounter(confirmAttemptsKey(email))
}

func (s *Store) GetCode(email string) (uint32, bool, error) {
	var item *memcache.Item
	err := s.withClient(func(c *memcache.Client) error {
		var getErr error
		item, getErr = c.Get(emailCacheKey(email))
		return getErr
	})
	if err != nil {
		if errors.Is(err, memcache.ErrCacheMiss) {
			return 0, false, nil
		}
		return 0, false, err
	}
	if len(item.Value) < 4 {
		return 0, false, nil
	}
	return binary.LittleEndian.Uint32(item.Value), true, nil
}

func (s *Store) DeleteCode(email string) error {
	err := s.withClient(func(c *memcache.Client) error {
		return c.Delete(emailCacheKey(email))
	})
	if err != nil && !errors.Is(err, memcache.ErrCacheMiss) {
		return err
	}
	return s.deleteCounter(confirmAttemptsKey(email))
}

func (s *Store) GetAttempts(email string) (int, error) {
	return s.getCounter(confirmAttemptsKey(email))
}

func (s *Store) IncrementAttempts(email string) (int, error) {
	return s.incrementCounter(confirmAttemptsKey(email), confirmCodeExpiration)
}

func (s *Store) GetLoginAttempts(login string) (int, error) {
	return s.getCounter(loginAttemptKey(login))
}

func (s *Store) IncrementLoginAttempts(login string) (int, error) {
	return s.incrementCounter(loginAttemptKey(login), loginAttemptExpiration)
}

func (s *Store) ResetLoginAttempts(login string) error {
	return s.deleteCounter(loginAttemptKey(login))
}

func (s *Store) Increment(key string, expirationSeconds int32) (int, error) {
	return s.incrementCounter(key, expirationSeconds)
}

func (s *Store) getCounter(key string) (int, error) {
	var item *memcache.Item
	err := s.withClient(func(c *memcache.Client) error {
		var getErr error
		item, getErr = c.Get(key)
		return getErr
	})
	if err != nil {
		if errors.Is(err, memcache.ErrCacheMiss) {
			return 0, nil
		}
		return 0, err
	}
	n, err := strconv.Atoi(string(item.Value))
	if err != nil {
		return 0, nil
	}
	return n, nil
}

func (s *Store) incrementCounter(key string, expiration int32) (int, error) {
	value, err := s.memcachedIncrement(key)
	if err == nil {
		return int(value), nil
	}
	if !errors.Is(err, memcache.ErrCacheMiss) {
		return 0, err
	}

	err = s.withClient(func(c *memcache.Client) error {
		return c.Add(&memcache.Item{
			Key:        key,
			Value:      []byte("1"),
			Expiration: expiration,
		})
	})
	if err == nil {
		return 1, nil
	}
	if !errors.Is(err, memcache.ErrNotStored) {
		return 0, err
	}

	value, err = s.memcachedIncrement(key)
	if err != nil {
		return 0, err
	}
	return int(value), nil
}

func (s *Store) memcachedIncrement(key string) (uint64, error) {
	var value uint64
	err := s.withClient(func(c *memcache.Client) error {
		var incErr error
		value, incErr = c.Increment(key, 1)
		return incErr
	})
	return value, err
}

func (s *Store) deleteCounter(key string) error {
	err := s.withClient(func(c *memcache.Client) error {
		return c.Delete(key)
	})
	if err != nil && !errors.Is(err, memcache.ErrCacheMiss) {
		return err
	}
	return nil
}
