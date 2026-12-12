package logic

import (
	"bytes"
	"context"
	"crypto/sha512"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"

	"gopkg.in/yaml.v3"
	"sourcebuild.cn/code/microservices/system/models"
)

func TestDesktopArtifacts(t *testing.T) {
	const file = "electron-vite-1.2.3-setup.exe"
	installer := []byte("MZ test installer")
	hash := sha512.Sum512(installer)
	digest := base64.StdEncoding.EncodeToString(hash[:])
	for _, tc := range []struct {
		name   string
		path   string
		digest string
		ok     bool
	}{
		{"matching build", file, digest, true},
		{"foreign address", "https://example.com/" + file, digest, false},
		{"wrong installer digest", file, base64.StdEncoding.EncodeToString(make([]byte, 64)), false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := fmt.Sprintf("version: 1.2.3\nfiles:\n  - url: %s\n    sha512: %s\n    size: %d\n", tc.path, tc.digest, len(installer))
			manifest, err := parseDesktopManifest(strings.NewReader(text))
			if err == nil {
				err = verifyDesktopInstaller(bytes.NewReader(installer), int64(len(installer)), manifest.Files[0])
			}
			if tc.ok {
				if err != nil || manifest.Version != "1.2.3" || manifest.Path != file {
					t.Fatalf("valid package rejected: %+v %v", manifest, err)
				}
			} else if !errors.Is(err, ErrDesktopRequest) {
				t.Fatalf("invalid package should be rejected: %v", err)
			}
		})
	}
}

func TestDesktopManifestUsesReleaseFiles(t *testing.T) {
	data, err := DesktopManifest(models.DesktopUpdateRelease{
		Version: "1.2.3", Installer: "electron-vite-1.2.3-setup.exe", InstallerSize: 123, SHA512: "test-digest",
	})
	if err != nil {
		t.Fatal(err)
	}
	var result desktopManifest
	if err := yaml.Unmarshal(data, &result); err != nil {
		t.Fatal(err)
	}
	if len(result.Files) != 1 || result.Files[0].URL != result.Path || result.Files[0].Size != 123 ||
		result.Files[0].SHA512 != result.SHA512 || result.Version != "1.2.3" {
		t.Fatalf("invalid updater manifest: %s", data)
	}
}

func TestDesktopObjectKeyKeepsLegacyReleases(t *testing.T) {
	legacy := "a9f72236-2f66-4b64-8a47-eaa7b0c77d3c"
	if desktopObjectKey(legacy, "setup.exe") != "desktop-updates/"+legacy+"/setup.exe" {
		t.Fatal("legacy release changed")
	}
	current := "0197f007-a87d-725d-a84e-a2b399351234"
	installer := desktopObjectKey(current, "setup.exe")
	if len(strings.TrimPrefix(strings.TrimSuffix(installer, ".exe"), "desktop-updates/")) != 22 ||
		desktopObjectKey(current, "setup.exe.blockmap") != installer+".blockmap" {
		t.Fatalf("incorrect short storage key: %s", installer)
	}
}

func TestDesktopUploadLinks(t *testing.T) {
	storage := s3.New(s3.Options{
		Region:       "test",
		BaseEndpoint: aws.String("https://s3.example.com"),
		Credentials:  credentials.NewStaticCredentialsProvider("test-key", "test-secret", ""),
	})
	ticket, err := buildDesktopUploadLinks(context.Background(), storage, "bucket")
	if err != nil {
		t.Fatal(err)
	}
	if len(ticket.ID) != 22 {
		t.Fatalf("invalid short upload ID: %s", ticket.ID)
	}
	for extension, link := range map[string]desktopUploadLink{
		".exe": ticket.Installer, ".exe.blockmap": ticket.Blockmap, ".yml": ticket.Manifest,
	} {
		target, err := url.Parse(link.URL)
		if err != nil || target.Host != "bucket.s3.example.com" ||
			target.Path != "/desktop-updates/uploads/"+ticket.ID+extension {
			t.Fatalf("wrong upload destination for %s", extension)
		}
		if link.Headers["x-amz-acl"] != "public-read" || target.Query().Get("X-Amz-Expires") != "900" ||
			!strings.Contains(target.Query().Get("X-Amz-SignedHeaders"), "x-amz-acl") {
			t.Fatalf("missing signed public ACL or expiration for %s", extension)
		}
		for key := range target.Query() {
			if strings.HasPrefix(strings.ToLower(key), "x-amz-checksum-") {
				t.Fatalf("upload URL included a checksum for an empty body: %s", key)
			}
		}
	}
}
