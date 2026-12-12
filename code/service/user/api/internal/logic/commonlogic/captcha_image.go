package commonlogic

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/spf13/viper"
)

const (
	captchaPicsumURL      = "https://picsum.photos/300/150"
	captchaBingAPIURL     = "https://cn.bing.com/HPImageArchive.aspx?format=js&idx=0&n=1"
	captchaBingHost       = "https://cn.bing.com"
	captchaImageTimeout   = 8 * time.Second
	captchaJSONMaxBytes   = 256 * 1024
	captchaImageMaxSize   = 4 * 1024 * 1024
	captchaImageMaxWidth  = 4096
	captchaImageMaxHeight = 4096
)

var captchaImageHTTPClient = &http.Client{Timeout: captchaImageTimeout}

type captchaImage struct {
	data []byte
	mime string
}

type captchaImageLoader struct {
	client   *http.Client
	imageURL string
	bingURL  string
	bingHost string
}

type bingImageResponse struct {
	Images []struct {
		URL     string `json:"url"`
		URLBase string `json:"urlbase"`
	} `json:"images"`
}

func loadCaptchaImage(ctx context.Context) (string, error) {
	imageData, err := (captchaImageLoader{
		client:   captchaImageHTTPClient,
		imageURL: viper.GetString("captcha.login.background_image_url"),
		bingURL:  captchaBingAPIURL,
		bingHost: captchaBingHost,
	}).load(ctx)
	if err != nil {
		return "", err
	}

	return "data:" + imageData.mime + ";base64," + base64.StdEncoding.EncodeToString(imageData.data), nil
}

func captchaImageSourceURL(configuredURL string) (string, error) {
	endpoint := strings.TrimSpace(configuredURL)
	if endpoint == "" {
		endpoint = captchaPicsumURL
	}

	parsed, err := url.Parse(endpoint)
	if err != nil {
		return "", fmt.Errorf("parse captcha image URL: %w", err)
	}
	if (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Hostname() == "" {
		return "", fmt.Errorf("invalid captcha image URL")
	}

	query := parsed.Query()
	query.Set("t", strconv.FormatInt(time.Now().UnixMilli(), 10))
	parsed.RawQuery = query.Encode()
	return parsed.String(), nil
}

func (l captchaImageLoader) load(ctx context.Context) (captchaImage, error) {
	if imageURL, err := captchaImageSourceURL(l.imageURL); err == nil {
		if imageData, fetchErr := l.fetchImage(ctx, imageURL); fetchErr == nil {
			return imageData, nil
		}
	}

	imageURL, err := l.fetchBingImageURL(ctx)
	if err == nil {
		if imageData, fetchErr := l.fetchImage(ctx, imageURL); fetchErr == nil {
			return imageData, nil
		}
	}

	return captchaImage{}, fmt.Errorf("online captcha image sources unavailable")
}

func (l captchaImageLoader) fetchBingImageURL(ctx context.Context) (string, error) {
	body, err := l.fetchJSON(ctx, l.bingURL)
	if err != nil {
		return "", err
	}

	var response bingImageResponse
	if err = json.Unmarshal(body, &response); err != nil {
		return "", fmt.Errorf("decode Bing image response: %w", err)
	}
	if len(response.Images) == 0 {
		return "", fmt.Errorf("Bing image response is empty")
	}

	imagePath := strings.TrimSpace(response.Images[0].URL)
	if imagePath == "" {
		imagePath = strings.TrimSpace(response.Images[0].URLBase)
	}
	return resolveBingImageURL(imagePath, l.bingHost)
}

func (l captchaImageLoader) fetchJSON(ctx context.Context, endpoint string) ([]byte, error) {
	client := l.client
	if client == nil {
		client = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}
	if resp.ContentLength > captchaJSONMaxBytes {
		return nil, fmt.Errorf("JSON response is too large")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, captchaJSONMaxBytes+1))
	if err != nil {
		return nil, err
	}
	if len(body) > captchaJSONMaxBytes {
		return nil, fmt.Errorf("JSON response is too large")
	}
	return body, nil
}

func (l captchaImageLoader) fetchImage(ctx context.Context, imageURL string) (captchaImage, error) {
	client := l.client
	if client == nil {
		client = http.DefaultClient
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, imageURL, nil)
	if err != nil {
		return captchaImage{}, err
	}
	req.Header.Set("Accept", "image/jpeg,image/png,image/gif;q=0.9,image/*;q=0.8")

	resp, err := client.Do(req)
	if err != nil {
		return captchaImage{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return captchaImage{}, fmt.Errorf("unexpected image status code: %d", resp.StatusCode)
	}
	if resp.ContentLength > captchaImageMaxSize {
		return captchaImage{}, fmt.Errorf("captcha image is too large")
	}

	contentType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || !strings.HasPrefix(contentType, "image/") {
		return captchaImage{}, fmt.Errorf("invalid captcha image content type")
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, captchaImageMaxSize+1))
	if err != nil {
		return captchaImage{}, err
	}
	if len(body) > captchaImageMaxSize {
		return captchaImage{}, fmt.Errorf("captcha image is too large")
	}

	return validateCaptchaImage(body)
}

func validateCaptchaImage(data []byte) (captchaImage, error) {
	if len(data) == 0 {
		return captchaImage{}, fmt.Errorf("captcha image is empty")
	}
	if detected := http.DetectContentType(data); !strings.HasPrefix(detected, "image/") {
		return captchaImage{}, fmt.Errorf("captcha response is not an image")
	}

	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return captchaImage{}, fmt.Errorf("decode captcha image: %w", err)
	}
	if config.Width <= 0 || config.Height <= 0 || config.Width > captchaImageMaxWidth || config.Height > captchaImageMaxHeight {
		return captchaImage{}, fmt.Errorf("captcha image dimensions are invalid")
	}

	imageMime, ok := map[string]string{
		"gif":  "image/gif",
		"jpeg": "image/jpeg",
		"png":  "image/png",
	}[format]
	if !ok {
		return captchaImage{}, fmt.Errorf("unsupported captcha image format: %s", format)
	}

	return captchaImage{data: data, mime: imageMime}, nil
}

func resolveBingImageURL(imagePath, bingHost string) (string, error) {
	if strings.TrimSpace(imagePath) == "" {
		return "", fmt.Errorf("Bing image URL is empty")
	}

	parsed, err := url.Parse(strings.TrimSpace(imagePath))
	if err != nil {
		return "", fmt.Errorf("parse Bing image URL: %w", err)
	}
	if parsed.IsAbs() {
		if parsed.Scheme != "http" && parsed.Scheme != "https" {
			return "", fmt.Errorf("unsupported Bing image URL scheme")
		}
		return parsed.String(), nil
	}

	base, err := url.Parse(bingHost)
	if err != nil {
		return "", fmt.Errorf("parse Bing host: %w", err)
	}
	resolved := base.ResolveReference(parsed)
	if resolved.Scheme != "http" && resolved.Scheme != "https" {
		return "", fmt.Errorf("unsupported Bing image URL scheme")
	}
	return resolved.String(), nil
}
