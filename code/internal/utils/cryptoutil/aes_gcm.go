package cryptoutil

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

func (a *AESCipher) GCMEncrypt(plaintext []byte) (*GCMEncryptResult, error) {
	if len(plaintext) == 0 {
		return nil, errors.New("plaintext cannot be empty")
	}

	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonce, err := generateSecureNonce(gcm.NonceSize())
	if err != nil {
		return nil, fmt.Errorf("failed to generate nonce: %w", err)
	}

	ciphertext := gcm.Seal(nil, nonce, plaintext, nil)

	return &GCMEncryptResult{
		Ciphertext: ciphertext,
		Nonce:      nonce,
	}, nil
}

func (a *AESCipher) GCMDecrypt(ciphertext, nonce []byte) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, errors.New("ciphertext cannot be empty")
	}

	if len(nonce) == 0 {
		return nil, errors.New("nonce cannot be empty")
	}

	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	if len(nonce) != gcm.NonceSize() {
		return nil, fmt.Errorf("invalid nonce length: %d bytes, must be %d bytes", len(nonce), gcm.NonceSize())
	}

	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to decrypt or verify integrity: %w", err)
	}

	return plaintext, nil
}

func (a *AESCipher) GCMEncryptToBase64(plaintext []byte) (string, error) {
	result, err := a.GCMEncrypt(plaintext)
	if err != nil {
		return "", err
	}

	combined := make([]byte, len(result.Nonce)+len(result.Ciphertext))
	copy(combined[:len(result.Nonce)], result.Nonce)
	copy(combined[len(result.Nonce):], result.Ciphertext)

	return base64.StdEncoding.EncodeToString(combined), nil
}

func (a *AESCipher) GCMDecryptFromBase64(encodedData string) ([]byte, error) {
	if encodedData == "" {
		return nil, errors.New("encoded data cannot be empty")
	}

	combined, err := base64.StdEncoding.DecodeString(encodedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	if len(combined) < 12 {
		return nil, errors.New("invalid data: too short to contain nonce")
	}

	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("failed to create GCM: %w", err)
	}

	nonceSize := gcm.NonceSize()
	if len(combined) < nonceSize {
		return nil, fmt.Errorf("invalid data: too short to contain nonce, expected at least %d bytes", nonceSize)
	}

	nonce := combined[:nonceSize]
	ciphertext := combined[nonceSize:]

	return a.GCMDecrypt(ciphertext, nonce)
}

func (a *AESCipher) GCMEncryptSeparate(plaintext []byte) (ciphertext, nonce []byte, err error) {
	result, err := a.GCMEncrypt(plaintext)
	if err != nil {
		return nil, nil, err
	}
	return result.Ciphertext, result.Nonce, nil
}

func (a *AESCipher) GCMEncryptSeparateBase64(plaintext []byte) (ciphertextB64, nonceB64 string, err error) {
	ciphertext, nonce, err := a.GCMEncryptSeparate(plaintext)
	if err != nil {
		return "", "", err
	}

	return base64.StdEncoding.EncodeToString(ciphertext),
		base64.StdEncoding.EncodeToString(nonce),
		nil
}

func (a *AESCipher) GCMDecryptSeparateBase64(ciphertextB64, nonceB64 string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	nonce, err := base64.StdEncoding.DecodeString(nonceB64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode nonce: %w", err)
	}

	return a.GCMDecrypt(ciphertext, nonce)
}
