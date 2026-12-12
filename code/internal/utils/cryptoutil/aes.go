package cryptoutil

import (
	"bytes"
	"crypto/aes"
	"crypto/rand"
	"errors"
	"fmt"
)

type AESCipher struct {
	key []byte
}

type EncryptResult struct {
	Ciphertext []byte
	IV         []byte
}

type GCMEncryptResult struct {
	Ciphertext []byte
	Nonce      []byte
}

func NewAESCipher(key string) (*AESCipher, error) {
	keyBytes := []byte(key)

	if err := validateKeyLength(keyBytes); err != nil {
		return nil, err
	}

	return &AESCipher{
		key: keyBytes,
	}, nil
}

func validateKeyLength(key []byte) error {
	switch len(key) {
	case 16, 24, 32:
		return nil
	default:
		return fmt.Errorf("invalid key length: %d bytes, must be 16, 24, or 32 bytes", len(key))
	}
}

func generateSecureIV() ([]byte, error) {
	iv := make([]byte, aes.BlockSize)
	if _, err := rand.Read(iv); err != nil {
		return nil, err
	}
	return iv, nil
}

func generateSecureNonce(size int) ([]byte, error) {
	nonce := make([]byte, size)
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return nonce, nil
}

func pkcs7Padding(data []byte, blockSize int) []byte {
	padding := blockSize - len(data)%blockSize
	padText := bytes.Repeat([]byte{byte(padding)}, padding)
	return append(data, padText...)
}

func pkcs7Unpadding(data []byte) ([]byte, error) {
	if len(data) == 0 {
		return nil, errors.New("data is empty")
	}

	paddingLen := int(data[len(data)-1])

	if paddingLen > len(data) || paddingLen == 0 {
		return nil, errors.New("invalid padding")
	}

	for i := len(data) - paddingLen; i < len(data); i++ {
		if data[i] != byte(paddingLen) {
			return nil, errors.New("invalid padding")
		}
	}

	return data[:len(data)-paddingLen], nil
}
