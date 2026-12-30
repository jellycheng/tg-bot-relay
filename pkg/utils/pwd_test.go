package utils

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("secret-pass")
	if err != nil {
		t.Fatalf("HashPassword: %v", err)
	}
	if hash == "" || hash == "secret-pass" {
		t.Fatalf("expected hashed password, got %q", hash)
	}
	if !CheckPassword(hash, "secret-pass") {
		t.Fatal("CheckPassword should accept original password")
	}
	if CheckPassword(hash, "wrong-pass") {
		t.Fatal("CheckPassword should reject wrong password")
	}
}
