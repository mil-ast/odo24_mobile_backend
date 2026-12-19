package password

import "github.com/mil-ast/odo24_mobile_backend/security"

type Hasher struct {
	slots chan struct{}
}

func New(maxConcurrent int) *Hasher {
	if maxConcurrent < 1 {
		maxConcurrent = 1
	}
	return &Hasher{slots: make(chan struct{}, maxConcurrent)}
}

func (h *Hasher) acquire() {
	h.slots <- struct{}{}
}

func (h *Hasher) release() {
	<-h.slots
}

func (h *Hasher) GenerateSalt() ([]byte, error) {
	return security.GenerateSalt()
}

func (h *Hasher) Hash(password, salt []byte) ([]byte, error) {
	h.acquire()
	defer h.release()
	return security.GetPasswordHash(password, salt)
}

func (h *Hasher) Verify(password, salt, stored []byte) (bool, bool, error) {
	h.acquire()
	defer h.release()
	return security.VerifyPassword(password, salt, stored)
}
