package cryptoutil

import (
	"testing"
)

func TestGCM(t *testing.T) {
	key := "1234567890123456"
	cipher, err := NewAESCipher(key)
	if err != nil {
		t.Fatalf("Failed to create cipher: %v", err)
	}

	plaintext := []byte("Hello, GCM mode encryption!")

	t.Run("BasicGCM", func(t *testing.T) {
		result, err := cipher.GCMEncrypt(plaintext)
		if err != nil {
			t.Fatalf("Failed to encrypt: %v", err)
		}

		decrypted, err := cipher.GCMDecrypt(result.Ciphertext, result.Nonce)
		if err != nil {
			t.Fatalf("Failed to decrypt: %v", err)
		}

		if string(decrypted) != string(plaintext) {
			t.Errorf("Decrypted text doesn't match original. Got: %s, Want: %s",
				string(decrypted), string(plaintext))
		}
	})

	t.Run("GCMBase64", func(t *testing.T) {
		encoded, err := cipher.GCMEncryptToBase64(plaintext)
		if err != nil {
			t.Fatalf("Failed to encrypt to base64: %v", err)
		}

		decoded, err := cipher.GCMDecryptFromBase64(encoded)
		if err != nil {
			t.Fatalf("Failed to decrypt from base64: %v", err)
		}

		if string(decoded) != string(plaintext) {
			t.Errorf("Decrypted text doesn't match original. Got: %s, Want: %s",
				string(decoded), string(plaintext))
		}
	})

	t.Run("GCMSeparate", func(t *testing.T) {
		ciphertext, nonce, err := cipher.GCMEncryptSeparate(plaintext)
		if err != nil {
			t.Fatalf("Failed to encrypt separate: %v", err)
		}

		decrypted, err := cipher.GCMDecrypt(ciphertext, nonce)
		if err != nil {
			t.Fatalf("Failed to decrypt separate: %v", err)
		}

		if string(decrypted) != string(plaintext) {
			t.Errorf("Decrypted text doesn't match original. Got: %s, Want: %s",
				string(decrypted), string(plaintext))
		}
	})

	t.Run("GCMSeparateBase64", func(t *testing.T) {
		ciphertextB64, nonceB64, err := cipher.GCMEncryptSeparateBase64(plaintext)
		if err != nil {
			t.Fatalf("Failed to encrypt separate base64: %v", err)
		}

		decrypted, err := cipher.GCMDecryptSeparateBase64(ciphertextB64, nonceB64)
		if err != nil {
			t.Fatalf("Failed to decrypt separate base64: %v", err)
		}

		if string(decrypted) != string(plaintext) {
			t.Errorf("Decrypted text doesn't match original. Got: %s, Want: %s",
				string(decrypted), string(plaintext))
		}
	})

	t.Run("EmptyData", func(t *testing.T) {
		_, err := cipher.GCMEncrypt([]byte{})
		if err == nil {
			t.Error("Expected error for empty plaintext")
		}

		_, err = cipher.GCMDecrypt([]byte{}, []byte{})
		if err == nil {
			t.Error("Expected error for empty ciphertext")
		}
	})

	t.Run("IntegrityCheck", func(t *testing.T) {
		result, err := cipher.GCMEncrypt(plaintext)
		if err != nil {
			t.Fatalf("Failed to encrypt: %v", err)
		}

		tampered := make([]byte, len(result.Ciphertext))
		copy(tampered, result.Ciphertext)
		tampered[0] ^= 0x01

		_, err = cipher.GCMDecrypt(tampered, result.Nonce)
		if err == nil {
			t.Error("Expected integrity verification error")
		}
	})
}
