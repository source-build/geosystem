package cryptoutil

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"errors"
	"fmt"
)

func (a *AESCipher) CBCEncrypt(plaintext []byte) (*EncryptResult, error) {
	if len(plaintext) == 0 {
		return nil, errors.New("plaintext cannot be empty")
	}

	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	iv, err := generateSecureIV()
	if err != nil {
		return nil, fmt.Errorf("failed to generate IV: %w", err)
	}

	paddedData := pkcs7Padding(plaintext, aes.BlockSize)

	ciphertext := make([]byte, len(paddedData))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(ciphertext, paddedData)

	return &EncryptResult{
		Ciphertext: ciphertext,
		IV:         iv,
	}, nil
}

func (a *AESCipher) CBCDecrypt(ciphertext, iv []byte) ([]byte, error) {
	if len(ciphertext) == 0 {
		return nil, errors.New("ciphertext cannot be empty")
	}

	if len(iv) != aes.BlockSize {
		return nil, fmt.Errorf("invalid IV length: %d bytes, must be %d bytes", len(iv), aes.BlockSize)
	}

	if len(ciphertext)%aes.BlockSize != 0 {
		return nil, errors.New("ciphertext length must be multiple of block size")
	}

	block, err := aes.NewCipher(a.key)
	if err != nil {
		return nil, fmt.Errorf("failed to create cipher: %w", err)
	}

	plaintext := make([]byte, len(ciphertext))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(plaintext, ciphertext)

	unpaddedData, err := pkcs7Unpadding(plaintext)
	if err != nil {
		return nil, fmt.Errorf("failed to remove padding: %w", err)
	}

	return unpaddedData, nil
}

func (a *AESCipher) CBCEncryptToBase64(plaintext []byte) (string, error) {
	result, err := a.CBCEncrypt(plaintext)
	if err != nil {
		return "", err
	}

	combined := make([]byte, len(result.IV)+len(result.Ciphertext))
	copy(combined[:len(result.IV)], result.IV)
	copy(combined[len(result.IV):], result.Ciphertext)

	return base64.StdEncoding.EncodeToString(combined), nil
}

func (a *AESCipher) CBCDecryptFromBase64(encodedData string) ([]byte, error) {
	if encodedData == "" {
		return nil, errors.New("encoded data cannot be empty")
	}

	combined, err := base64.StdEncoding.DecodeString(encodedData)
	if err != nil {
		return nil, fmt.Errorf("failed to decode base64: %w", err)
	}

	if len(combined) < aes.BlockSize {
		return nil, errors.New("invalid data: too short to contain IV")
	}

	iv := combined[:aes.BlockSize]
	ciphertext := combined[aes.BlockSize:]

	return a.CBCDecrypt(ciphertext, iv)
}

func (a *AESCipher) CBCEncryptSeparate(plaintext []byte) (ciphertext, iv []byte, err error) {
	result, err := a.CBCEncrypt(plaintext)
	if err != nil {
		return nil, nil, err
	}
	return result.Ciphertext, result.IV, nil
}

func (a *AESCipher) CBCEncryptSeparateBase64(plaintext []byte) (ciphertextB64, ivB64 string, err error) {
	ciphertext, iv, err := a.CBCEncryptSeparate(plaintext)
	if err != nil {
		return "", "", err
	}

	return base64.StdEncoding.EncodeToString(ciphertext),
		base64.StdEncoding.EncodeToString(iv),
		nil
}

func (a *AESCipher) CBCDecryptSeparateBase64(ciphertextB64, ivB64 string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(ciphertextB64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode ciphertext: %w", err)
	}

	iv, err := base64.StdEncoding.DecodeString(ivB64)
	if err != nil {
		return nil, fmt.Errorf("failed to decode IV: %w", err)
	}

	return a.CBCDecrypt(ciphertext, iv)
}
