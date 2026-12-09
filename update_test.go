package main

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo/netproxy"
)

func TestPublishedUpdateIntegrity(t *testing.T) {
	configuration, err := os.ReadFile("mygo.json")
	if err != nil {
		t.Fatal(err)
	}
	var config struct {
		Updates struct {
			URL       string `json:"url"`
			PublicKey string `json:"publicKey"`
		} `json:"updates"`
	}
	if err := json.Unmarshal(configuration, &config); err != nil {
		t.Fatal(err)
	}
	if config.Updates.URL != "https://pub-a10cccd3a68c4c18a5d4b3937de0dffd.r2.dev/snapbridge" {
		t.Fatalf("更新地址不符合项目配置: %s", config.Updates.URL)
	}
	key, err := base64.StdEncoding.DecodeString(config.Updates.PublicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		t.Fatalf("更新签名公钥无效: %v", err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	t.Cleanup(cancel)
	client := &http.Client{Transport: netproxy.Transport()}
	fetch := func(url string, limit int64) []byte {
		t.Helper()
		request, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			t.Fatal(err)
		}
		request.Header.Set("User-Agent", "mygo-updater")
		response, err := client.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		defer func() {
			if err := response.Body.Close(); err != nil {
				t.Error(err)
			}
		}()
		if response.StatusCode != http.StatusOK {
			t.Fatalf("下载更新文件失败: %s %s", url, response.Status)
		}
		data, err := io.ReadAll(io.LimitReader(response.Body, limit+1))
		if err != nil {
			t.Fatal(err)
		}
		if int64(len(data)) > limit {
			t.Fatalf("更新文件超出大小限制: %s", url)
		}
		return data
	}
	var manifest struct {
		Version   string `json:"version"`
		URL       string `json:"url"`
		Size      int64  `json:"size"`
		Signature string `json:"signature"`
	}
	if err := json.Unmarshal(fetch(config.Updates.URL+"/update-windows-amd64.json", 1<<20), &manifest); err != nil {
		t.Fatal(err)
	}
	if manifest.Version == "" || !strings.HasPrefix(manifest.URL, "https://") || manifest.Size <= 0 || manifest.Size > 1<<30 {
		t.Fatalf("更新清单字段无效: %+v", manifest)
	}
	archive := fetch(manifest.URL, manifest.Size)
	if int64(len(archive)) != manifest.Size {
		t.Fatalf("完整更新包大小不一致: %d / %d", len(archive), manifest.Size)
	}
	signature, err := base64.StdEncoding.DecodeString(manifest.Signature)
	if err != nil {
		t.Fatal(err)
	}
	digest := sha256.Sum256(archive)
	if !ed25519.Verify(ed25519.PublicKey(key), digest[:], signature) {
		t.Fatal("完整更新包签名验证失败")
	}
	t.Logf("公开更新 %s 完整包 %d 字节，SHA256 %x，签名通过", manifest.Version, len(archive), digest)
}
