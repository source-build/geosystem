package publisher

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestPrivateKeyRoundTrip(t *testing.T) {
	t.Setenv(masterKeyEnv, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	_, publicKey, encryptedKey, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	private, err := DecryptPrivateKey(encryptedKey)
	if err != nil {
		t.Fatal(err)
	}
	block, _ := pem.Decode([]byte(publicKey))
	if block == nil {
		t.Fatal("invalid public key PEM")
	}
	parsed, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	public, ok := parsed.(*rsa.PublicKey)
	if !ok || public.N.Cmp(private.PublicKey.N) != 0 || public.E != private.PublicKey.E {
		t.Fatal("private and public keys do not match")
	}
}

func TestReadReceiptToken(t *testing.T) {
	t.Setenv(masterKeyEnv, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	first, err := ReadReceiptToken("vip-01", "delivery-01")
	if err != nil || len(first) != 64 {
		t.Fatalf("failed to derive read token: %v", err)
	}
	again, err := ReadReceiptToken("vip-01", "delivery-01")
	if err != nil || first != again {
		t.Fatal("read token changed across retries")
	}
	other, err := ReadReceiptToken("vip-02", "delivery-01")
	if err != nil || first == other {
		t.Fatal("read token was not bound to the customer")
	}
	other, err = ReadReceiptToken("vip-01", "delivery-02")
	if err != nil || first == other {
		t.Fatal("read token was not bound to the delivery")
	}
}

func TestInvalidAcknowledgement(t *testing.T) {
	t.Setenv(masterKeyEnv, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	keyID, _, privateKey, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"code":0,"delivery_id":"another-delivery"}`))
	}))
	defer server.Close()
	client := &Client{httpClient: server.Client(), allowLocal: true}
	status, err := client.Send(context.Background(), server.URL+ReceivePath, keyID, privateKey, Notification{
		ProtocolVersion: 2, DeliveryID: "expected-delivery", CustomerID: "vip-01",
		NotificationType: "announcement", Title: "公告", Content: "内容", PublishedAt: time.Now(),
	})
	if status != http.StatusOK || err == nil {
		t.Fatalf("wrong acknowledgement was accepted: status=%d err=%v", status, err)
	}
}
