package commonlogic

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestCaptchaImageSourceURL(t *testing.T) {
	for _, test := range []struct {
		name     string
		endpoint string
		wantURL  string
	}{
		{name: "empty uses Picsum", wantURL: captchaPicsumURL},
		{name: "whitespace uses Picsum", endpoint: "  ", wantURL: captchaPicsumURL},
		{name: "custom source", endpoint: " https://uapis.cn/api/v1/random/image ", wantURL: "https://uapis.cn/api/v1/random/image"},
		{name: "preserves query and fragment", endpoint: "https://example.com/image?type=nature&size=300#image", wantURL: "https://example.com/image?type=nature&size=300#image"},
		{name: "replaces existing timestamp", endpoint: "http://example.com/image?t=old&type=nature", wantURL: "http://example.com/image?type=nature"},
	} {
		t.Run(test.name, func(t *testing.T) {
			before := time.Now().UnixMilli()
			endpoint, err := captchaImageSourceURL(test.endpoint)
			if err != nil {
				t.Fatalf("build image URL: %v", err)
			}
			parsed, err := url.Parse(endpoint)
			if err != nil {
				t.Fatalf("parse image URL: %v", err)
			}
			query := parsed.Query()
			timestamps := query["t"]
			if len(timestamps) != 1 {
				t.Fatalf("expected one timestamp, got %v", timestamps)
			}
			stamp, err := strconv.ParseInt(timestamps[0], 10, 64)
			if err != nil || stamp < before || stamp > time.Now().UnixMilli() {
				t.Fatalf("invalid timestamp: %q", timestamps[0])
			}
			query.Del("t")
			parsed.RawQuery = query.Encode()
			want, _ := url.Parse(test.wantURL)
			want.RawQuery = want.Query().Encode()
			if parsed.String() != want.String() {
				t.Fatalf("expected %q without timestamp, got %q", want, parsed)
			}
		})
	}
}

func TestCaptchaImageSourceURLRejectsInvalidURL(t *testing.T) {
	for _, endpoint := range []string{"/image", "ftp://example.com/image", "file:///tmp/image.png", "https:///image", "https://%"} {
		if _, err := captchaImageSourceURL(endpoint); err == nil {
			t.Errorf("expected invalid URL %q to be rejected", endpoint)
		}
	}
}

func TestCaptchaImageLoaderPrefersConfiguredSource(t *testing.T) {
	imageData := testCaptchaPNG(t)
	bingCalled := false

	picsumServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Query().Get("t") == "" || r.URL.Query().Get("category") != "nature" {
			t.Error("configured source must receive timestamp and original query")
		}
		w.Header().Set("Content-Type", "image/png")
		_, _ = w.Write(imageData)
	}))
	defer picsumServer.Close()

	bingServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bingCalled = true
		http.Error(w, "unexpected request", http.StatusInternalServerError)
	}))
	defer bingServer.Close()

	loader := captchaImageLoader{
		client:   picsumServer.Client(),
		imageURL: picsumServer.URL + "?category=nature",
		bingURL:  bingServer.URL,
		bingHost: bingServer.URL,
	}
	result, err := loader.load(context.Background())
	if err != nil {
		t.Fatalf("load captcha image: %v", err)
	}
	if result.mime != "image/png" {
		t.Fatalf("expected PNG MIME, got %q", result.mime)
	}
	if !bytes.Equal(result.data, imageData) {
		t.Fatal("loaded image does not match Picsum response")
	}
	if bingCalled {
		t.Fatal("Bing should not be requested when Picsum succeeds")
	}
}

func TestCaptchaImageLoaderFallsBackToBing(t *testing.T) {
	imageData := testCaptchaPNG(t)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/picsum":
			http.Error(w, "Picsum unavailable", http.StatusBadGateway)
		case "/bing-api":
			w.Header().Set("Content-Type", "application/json")
			_ = json.NewEncoder(w).Encode(map[string]any{
				"images": []map[string]string{{"url": "/bing-image"}},
			})
		case "/bing-image":
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write(imageData)
		default:
			http.NotFound(w, r)
		}
	}))
	defer server.Close()

	loader := captchaImageLoader{
		client:   server.Client(),
		imageURL: server.URL + "/picsum",
		bingURL:  server.URL + "/bing-api",
		bingHost: server.URL,
	}
	result, err := loader.load(context.Background())
	if err != nil {
		t.Fatalf("load captcha image from Bing: %v", err)
	}
	if result.mime != "image/png" {
		t.Fatalf("expected PNG MIME, got %q", result.mime)
	}
	if !bytes.Equal(result.data, imageData) {
		t.Fatal("loaded image does not match Bing response")
	}
}

func TestCaptchaImageLoaderRejectsInvalidImage(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "image/png")
		_, _ = fmt.Fprint(w, "not an image")
	}))
	defer server.Close()

	loader := captchaImageLoader{client: server.Client()}
	if _, err := loader.fetchImage(context.Background(), server.URL); err == nil {
		t.Fatal("expected invalid image to be rejected")
	}
}

func TestResolveBingImageURL(t *testing.T) {
	resolved, err := resolveBingImageURL("/th?id=example.jpg", "https://cn.bing.com")
	if err != nil {
		t.Fatalf("resolve relative Bing URL: %v", err)
	}
	if resolved != "https://cn.bing.com/th?id=example.jpg" {
		t.Fatalf("unexpected resolved URL: %q", resolved)
	}

	resolved, err = resolveBingImageURL("https://cn.bing.com/th?id=example.jpg", "https://cn.bing.com")
	if err != nil {
		t.Fatalf("resolve absolute Bing URL: %v", err)
	}
	if !strings.HasPrefix(resolved, "https://cn.bing.com/") {
		t.Fatalf("unexpected absolute URL: %q", resolved)
	}
}

func testCaptchaPNG(t *testing.T) []byte {
	t.Helper()

	var buffer bytes.Buffer
	if err := png.Encode(&buffer, image.NewRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatalf("encode test image: %v", err)
	}
	return buffer.Bytes()
}
