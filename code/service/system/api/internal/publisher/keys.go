package publisher

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"os"

	"sourcebuild.cn/code/microservices/internal/utils/cryptoutil"
)

const masterKeyEnv = "SOURCEBUILD_UPDATE_MASTER_KEY"

func GenerateKeys() (keyID, publicKey, encryptedPrivateKey string, err error) {
	private, public := cryptoutil.NewRsa("", "").CreateKeys(3072)
	if private == "" || public == "" {
		return "", "", "", errors.New("生成客户密钥失败")
	}
	block, _ := pem.Decode([]byte(private))
	if block == nil {
		return "", "", "", errors.New("生成的客户私钥格式无效")
	}
	if _, err = x509.ParsePKCS1PrivateKey(block.Bytes); err != nil {
		return "", "", "", err
	}
	id := make([]byte, 16)
	if _, err = rand.Read(id); err != nil {
		return "", "", "", err
	}
	encryptedPrivateKey, err = EncryptPrivateKey(private)
	if err != nil {
		return "", "", "", err
	}
	return hex.EncodeToString(id), public, encryptedPrivateKey, nil
}

func EncryptPrivateKey(privateKey string) (string, error) {
	key, err := masterKey()
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err = rand.Read(nonce); err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(aead.Seal(nonce, nonce, []byte(privateKey), nil)), nil
}

func DecryptPrivateKey(ciphertext string) (*rsa.PrivateKey, error) {
	key, err := masterKey()
	if err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(ciphertext)
	if err != nil {
		return nil, errors.New("密钥数据格式无效")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	if len(data) < aead.NonceSize() {
		return nil, errors.New("密钥数据长度无效")
	}
	privatePEM, err := aead.Open(nil, data[:aead.NonceSize()], data[aead.NonceSize():], nil)
	if err != nil {
		return nil, errors.New("密钥解密失败")
	}
	privateBlock, _ := pem.Decode(privatePEM)
	if privateBlock == nil {
		return nil, errors.New("私钥格式无效")
	}
	private, err := x509.ParsePKCS1PrivateKey(privateBlock.Bytes)
	if err != nil {
		return nil, errors.New("私钥格式无效")
	}
	return private, nil
}

func ReadReceiptToken(customerID, deliveryID string) (string, error) {
	if customerID == "" || deliveryID == "" {
		return "", errors.New("通知标识无效")
	}
	key, err := masterKey()
	if err != nil {
		return "", err
	}
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte("update-read-receipt-v1\n" + customerID + "\n" + deliveryID))
	return hex.EncodeToString(mac.Sum(nil)), nil
}

func masterKey() ([]byte, error) {
	key, err := base64.StdEncoding.DecodeString(os.Getenv(masterKeyEnv))
	if err != nil || len(key) != 32 {
		return nil, errors.New("更新发布主密钥未配置或格式无效")
	}
	return key, nil
}
