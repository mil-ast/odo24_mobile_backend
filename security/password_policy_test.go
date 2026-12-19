package security

import (
	"strconv"
	"strings"
	"testing"
)

func TestValidateNewPassword(t *testing.T) {
	if err := ValidateNewPassword("short"); err != ErrPasswordTooShort {
		t.Fatalf("short password: %v", err)
	}
	if err := ValidateNewPassword("longenough"); err != nil {
		t.Fatalf("valid password: %v", err)
	}

	tooLong := make([]byte, MaxPasswordLen+1)
	for i := range tooLong {
		tooLong[i] = 'a'
	}
	if err := ValidateNewPassword(string(tooLong)); err != ErrPasswordTooLong {
		t.Fatalf("long password: %v", err)
	}
}

func TestPasswordLengthMessageUsesConstants(t *testing.T) {
	got := PasswordLengthMessage()
	if !strings.Contains(got, strconv.Itoa(MinNewPasswordLen)) || !strings.Contains(got, strconv.Itoa(MaxPasswordLen)) {
		t.Fatalf("message %q must include min=%d and max=%d", got, MinNewPasswordLen, MaxPasswordLen)
	}
}

func TestValidatePasswordForLoginAllowsShort(t *testing.T) {
	if err := ValidatePasswordForLogin("a"); err != nil {
		t.Fatalf("existing short password should pass length check: %v", err)
	}
}
