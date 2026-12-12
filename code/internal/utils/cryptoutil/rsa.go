package cryptoutil

import (
	"bytes"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"encoding/base64"
	"encoding/pem"
	"errors"
	"strconv"
	"strings"
)

type Rsa struct {
	privateKey    string
	publicKey     string
	rsaPrivateKey *rsa.PrivateKey
	rsaPublicKey  *rsa.PublicKey
}

func NewRsa(publicKey, privateKey string) *Rsa {
	rsaObj := &Rsa{
		privateKey: privateKey,
		publicKey:  publicKey,
	}

	rsaObj.init()

	return rsaObj
}

func (t *Rsa) init() {
	if t.privateKey != "" {
		block, _ := pem.Decode([]byte(t.privateKey))
		if strings.Index(t.privateKey, "BEGIN RSA") > 0 {
			t.rsaPrivateKey, _ = x509.ParsePKCS1PrivateKey(block.Bytes)
		} else {
			privateKey, _ := x509.ParsePKCS8PrivateKey(block.Bytes)
			t.rsaPrivateKey = privateKey.(*rsa.PrivateKey)
		}
	}

	if t.publicKey != "" {
		block, _ := pem.Decode([]byte(t.publicKey))
		publickKey, _ := x509.ParsePKIXPublicKey(block.Bytes)
		t.rsaPublicKey = publickKey.(*rsa.PublicKey)
	}
}

func (t *Rsa) EncryptPKCS1(data []byte) ([]byte, error) {
	blockLen := t.rsaPublicKey.N.BitLen()/8 - 11
	chunks := t.split(data, blockLen)
	buf := bytes.NewBufferString("")
	for _, chunk := range chunks {
		bts, err := rsa.EncryptPKCS1v15(rand.Reader, t.rsaPublicKey, chunk)
		if err != nil {
			return nil, err
		}

		buf.Write(bts)
	}

	return buf.Bytes(), nil
}

func (t *Rsa) EncryptPKCS1ToString(data []byte) (string, error) {
	res, err := t.EncryptPKCS1(data)
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(res), nil
}

func (t *Rsa) DecryptPKCS1(secretData []byte) ([]byte, error) {
	blockLen := t.rsaPublicKey.N.BitLen() / 8
	chunks := t.split(secretData, blockLen)
	buf := bytes.NewBufferString("")
	for _, chunk := range chunks {
		decrypted, err := rsa.DecryptPKCS1v15(rand.Reader, t.rsaPrivateKey, chunk)
		if err != nil {
			return nil, err
		}

		buf.Write(decrypted)
	}

	return buf.Bytes(), nil
}

func (t *Rsa) DecryptPKCS1FromString(data string) ([]byte, error) {
	ciphertext, err := base64.StdEncoding.DecodeString(data)
	if err != nil {
		return nil, err
	}

	pkcs1, err := t.DecryptPKCS1(ciphertext)
	if err != nil {
		return nil, err
	}

	return pkcs1, nil
}

func (t *Rsa) EncryptOAEP(label, data []byte) ([]byte, error) {
	blockLength := t.rsaPublicKey.N.BitLen()/8 - sha256.New().Size()*2 - 2
	if len(data) > blockLength {
		return nil, errors.New("length cannot be greater than" + strconv.Itoa(blockLength))
	}

	return rsa.EncryptOAEP(sha256.New(), rand.Reader, t.rsaPublicKey, data, label)
}

func (t *Rsa) DecryptOAEP(secretData, label []byte) ([]byte, error) {
	return rsa.DecryptOAEP(sha256.New(), rand.Reader, t.rsaPrivateKey, secretData, label)
}

func (t *Rsa) Sign(data []byte, algorithmSign crypto.Hash) ([]byte, error) {
	hash := algorithmSign.New()
	hash.Write(data)
	sign, err := rsa.SignPKCS1v15(rand.Reader, t.rsaPrivateKey, algorithmSign, hash.Sum(nil))
	if err != nil {
		return nil, err
	}
	return sign, err
}

func (t *Rsa) Verify(data []byte, sign []byte, algorithmSign crypto.Hash) bool {
	h := algorithmSign.New()
	h.Write(data)
	return rsa.VerifyPKCS1v15(t.rsaPublicKey, algorithmSign, h.Sum(nil), sign) == nil
}

func (t *Rsa) CreateKeys(keyLength int) (privateKey, publicKey string) {
	rsaPrivateKey, err := rsa.GenerateKey(rand.Reader, keyLength)
	if err != nil {
		return
	}

	privateKey = string(pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: x509.MarshalPKCS1PrivateKey(rsaPrivateKey),
	}))

	derPkix, err := x509.MarshalPKIXPublicKey(&rsaPrivateKey.PublicKey)
	if err != nil {
		return
	}

	publicKey = string(pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: derPkix,
	}))
	return
}

func (t *Rsa) CreatePkcs8Keys(keyLength int) (privateKey, publicKey string) {
	rsaPrivateKey, err := rsa.GenerateKey(rand.Reader, keyLength)
	if err != nil {
		return
	}

	privateKey = string(pem.EncodeToMemory(&pem.Block{
		Type:  "PRIVATE KEY",
		Bytes: t.MarshalPKCS8PrivateKey(rsaPrivateKey),
	}))

	derPkix, err := x509.MarshalPKIXPublicKey(&rsaPrivateKey.PublicKey)
	if err != nil {
		return
	}

	publicKey = string(pem.EncodeToMemory(&pem.Block{
		Type:  "PUBLIC KEY",
		Bytes: derPkix,
	}))
	return
}

func (t *Rsa) MarshalPKCS8PrivateKey(key *rsa.PrivateKey) []byte {
	info := struct {
		Version             int
		PrivateKeyAlgorithm []asn1.ObjectIdentifier
		PrivateKey          []byte
	}{}
	info.Version = 0
	info.PrivateKeyAlgorithm = make([]asn1.ObjectIdentifier, 1)
	info.PrivateKeyAlgorithm[0] = asn1.ObjectIdentifier{1, 2, 840, 113549, 1, 1, 1}
	info.PrivateKey = x509.MarshalPKCS1PrivateKey(key)
	k, _ := asn1.Marshal(info)
	return k
}

func (t *Rsa) split(buf []byte, lim int) [][]byte {
	var chunk []byte
	chunks := make([][]byte, 0, len(buf)/lim+1)
	for len(buf) >= lim {
		chunk, buf = buf[:lim], buf[lim:]
		chunks = append(chunks, chunk)
	}
	if len(buf) > 0 {
		chunks = append(chunks, buf[:])
	}
	return chunks
}
