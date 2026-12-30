package utils

import "testing"

func TestEncryptDecrypt(t *testing.T) {
	cipherText, err := Encrypt("你好, relay", "demo-secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}
	if cipherText == "" || cipherText == "你好, relay" {
		t.Fatalf("expected ciphertext, got %q", cipherText)
	}

	plainText, err := Decrypt(cipherText, "demo-secret")
	if err != nil {
		t.Fatalf("Decrypt: %v", err)
	}
	if plainText != "你好, relay" {
		t.Fatalf("Decrypt got %q", plainText)
	}
}

func TestDecryptRejectsWrongSecretAndTamper(t *testing.T) {
	cipherText, err := Encrypt("payload", "demo-secret")
	if err != nil {
		t.Fatalf("Encrypt: %v", err)
	}

	if _, err := Decrypt(cipherText, "other-secret"); err == nil {
		t.Fatal("Decrypt should reject wrong secret")
	}

	tampered := []byte(cipherText)
	tampered[len(tampered)-1] ^= 1
	if _, err := Decrypt(string(tampered), "demo-secret"); err == nil {
		t.Fatal("Decrypt should reject tampered ciphertext")
	}
}

func TestEncryptDecryptRejectEmptySecret(t *testing.T) {
	if _, err := Encrypt("payload", ""); err == nil {
		t.Fatal("Encrypt should reject empty secret")
	}
	if _, err := Decrypt("payload", ""); err == nil {
		t.Fatal("Decrypt should reject empty secret")
	}
}
