package password

import "testing"

func TestServiceHashAndVerify(t *testing.T) {
	service := New()
	hash, err := service.Hash("secret-123")
	if err != nil {
		t.Fatalf("hash password: %v", err)
	}
	if !service.Verify("secret-123", hash) {
		t.Fatal("expected password to verify")
	}
	if service.Verify("wrong-password", hash) {
		t.Fatal("expected invalid password to fail verification")
	}
}

func TestServiceVerifyRejectsInvalidPHC(t *testing.T) {
	service := New()
	if service.Verify("secret-123", "not-a-valid-hash") {
		t.Fatal("expected invalid phc string to fail verification")
	}
}
