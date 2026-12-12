package payment

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"fmt"
)

func BizContentAESDecrypt(content, key string) ([]byte, error) {
	encryptedBytes, err := base64.StdEncoding.DecodeString(content)
	if err != nil {
		return nil, fmt.Errorf("content base64 decode failed: %v", err)
	}

	keyBytes, err := base64.StdEncoding.DecodeString(key)
	if err != nil {
		return nil, fmt.Errorf("key base64 decode failed: %v", err)
	}

	keyLen := len(keyBytes)
	if keyLen != 16 && keyLen != 32 {
		return nil, fmt.Errorf("invalid aes key length: %d bytes (must be 16 or 32)", keyLen)
	}

	block, err := aes.NewCipher(keyBytes)
	if err != nil {
		return nil, fmt.Errorf("create aes cipher failed: %v", err)
	}

	iv := make([]byte, 16)
	mode := cipher.NewCBCDecrypter(block, iv)

	blockSize := block.BlockSize()
	if len(encryptedBytes)%blockSize != 0 {
		return nil, fmt.Errorf("encrypted content length invalid: %d (must be multiple of %d)", len(encryptedBytes), blockSize)
	}

	decrypted := make([]byte, len(encryptedBytes))
	mode.CryptBlocks(decrypted, encryptedBytes)

	decrypted = pkcs5Unpad(decrypted, blockSize)
	if decrypted == nil {
		return nil, fmt.Errorf("pkcs5 unpad failed (invalid padding)")
	}

	return decrypted, nil
}

func pkcs5Unpad(data []byte, blockSize int) []byte {
	if len(data) == 0 {
		return nil
	}

	paddingLen := int(data[len(data)-1])
	if paddingLen < 1 || paddingLen > blockSize || paddingLen > len(data) {
		return nil
	}

	for i := len(data) - paddingLen; i < len(data); i++ {
		if int(data[i]) != paddingLen {
			return nil
		}
	}

	return data[:len(data)-paddingLen]
}
