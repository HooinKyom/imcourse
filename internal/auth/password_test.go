package auth

import "testing"

func TestHashAndCheckPassword(t *testing.T) {
	hash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatalf("HashPassword returned error: %v", err)
	}
	if hash == "" || hash == "correct horse battery staple" {
		t.Fatalf("hash must be non-empty and must not equal the plain password")
	}
	if err := CheckPassword("correct horse battery staple", hash); err != nil {
		t.Fatalf("CheckPassword should accept the original password: %v", err)
	}
	if err := CheckPassword("wrong password", hash); err == nil {
		t.Fatalf("CheckPassword should reject a wrong password")
	}
}
