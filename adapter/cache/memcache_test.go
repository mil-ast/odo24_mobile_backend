package cache

import "testing"

func TestEmailCacheKeysDoNotCollide(t *testing.T) {
	first := "alice@bob.example.com"
	second := "alice.bob@example.com"

	if emailCacheKey(first) == emailCacheKey(second) {
		t.Fatalf("confirmation keys collide: %s", emailCacheKey(first))
	}
	if confirmAttemptsKey(first) == confirmAttemptsKey(second) {
		t.Fatal("attempt keys collide")
	}
	if loginAttemptKey(first) == loginAttemptKey(second) {
		t.Fatal("login keys collide")
	}
}

func TestEmailCacheKeysAreCaseInsensitive(t *testing.T) {
	if emailCacheKey("alice@example.com") != emailCacheKey("Alice@Example.com") {
		t.Fatal("case should share a key")
	}
}
