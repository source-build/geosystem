package publisher

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestSignedNotification(t *testing.T) {
	t.Setenv(masterKeyEnv, base64.StdEncoding.EncodeToString(make([]byte, 32)))
	keyID, publicKey, privateKey, err := GenerateKeys()
	if err != nil {
		t.Fatal(err)
	}
	publicBlock, _ := pem.Decode([]byte(publicKey))
	if publicBlock == nil {
		t.Fatal("invalid public key PEM")
	}
	parsed, err := x509.ParsePKIXPublicKey(publicBlock.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	public := parsed.(*rsa.PublicKey)
	deliveryID := "delivery-test-1"
	const endpointPath = "/api" + ReceivePath
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != endpointPath {
			t.Errorf("unexpected request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
			return
		}
		var payload Notification
		var raw json.RawMessage
		if err := json.NewDecoder(r.Body).Decode(&raw); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := json.Unmarshal(raw, &payload); err != nil {
			t.Error(err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if payload.DeliveryID != deliveryID || payload.CustomerID != "vip-01" || payload.ProtocolVersion != 2 || payload.NotificationType != "version" || payload.VersionCode == nil || *payload.VersionCode != 100 {
			t.Errorf("unexpected payload: %+v", payload)
		}
		if r.Header.Get("X-Update-Key-ID") != keyID {
			t.Error("wrong key ID")
		}
		if _, err := strconv.ParseInt(r.Header.Get("X-Update-Timestamp"), 10, 64); err != nil {
			t.Error(err)
		}
		hash := sha256.Sum256(raw)
		canonical := strings.Join([]string{http.MethodPost, endpointPath, payload.CustomerID, keyID,
			r.Header.Get("X-Update-Timestamp"), r.Header.Get("X-Update-Nonce"), hex.EncodeToString(hash[:])}, "\n")
		signature, err := base64.StdEncoding.DecodeString(r.Header.Get("X-Update-Signature"))
		if err != nil {
			t.Error(err)
		} else {
			digest := sha256.Sum256([]byte(canonical))
			if err := rsa.VerifyPKCS1v15(public, crypto.SHA256, digest[:], signature); err != nil {
				t.Error("signature verification failed")
			}
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"code":0,"delivery_id":"delivery-test-1"}`))
	}))
	defer server.Close()

	client := &Client{httpClient: server.Client(), allowLocal: true}
	versionCode, version := int64(100), "1.0.0"
	status, err := client.Send(context.Background(), server.URL+endpointPath, keyID, privateKey, Notification{
		ProtocolVersion: 2, DeliveryID: deliveryID, CustomerID: "vip-01", NotificationType: "version",
		VersionCode: &versionCode, Version: &version, Title: "版本更新", Content: "更新内容", PublishedAt: time.Now().UTC(),
	})
	if err != nil || status != http.StatusOK {
		t.Fatalf("send failed: status=%d err=%v", status, err)
	}
}

func TestRejectUnsafeCustomerURL(t *testing.T) {
	for _, target := range []string{
		"http://example.com", "https://localhost", "https://127.0.0.1",
		"https://10.0.0.1", "https://example.com/path", "https://user:pass@example.com",
		"https://example.com:8443", "https://example.com?redirect=1",
	} {
		if err := ValidateBaseURL(target); err == nil {
			t.Errorf("accepted unsafe customer URL %q", target)
		}
	}
}

func TestValidateAPIEndpoint(t *testing.T) {
	for _, endpoint := range []string{"https://api.example.com", "https://api.example.com/api/"} {
		if err := ValidateAPIEndpoint(endpoint); err != nil {
			t.Fatal(err)
		}
	}
	for _, target := range []string{
		"http://api.example.com/api",
		"https://127.0.0.1/hooks/release", "https://localhost/hooks/release",
		"https://api.example.com:8443/hooks/release", "https://user:pass@api.example.com/hooks/release",
		"https://api.example.com/hooks/release?token=1", "https://api.example.com/hooks/release#fragment",
		"https://api.example.com/hooks/../release", "https://api.example.com/hooks/%72elease",
	} {
		if err := ValidateAPIEndpoint(target); err == nil {
			t.Errorf("accepted unsafe API endpoint %q", target)
		}
	}
}

func TestPrivateKeyMasterKeyRequired(t *testing.T) {
	t.Setenv(masterKeyEnv, "")
	if _, _, _, err := GenerateKeys(); err == nil {
		t.Fatal("generated a private key without a master key")
	}
}
