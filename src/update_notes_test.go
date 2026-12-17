package main

import (
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSelectLocalizedReleaseNotes(t *testing.T) {
	notes := strings.Join([]string{
		"### 简体中文",
		"- 中文更新",
		"",
		"### English",
		"- English update",
		"",
		"### 日本語",
		"- 日本語の更新",
		"",
		"### Русский",
		"- Русское обновление",
	}, "\n")
	for _, test := range []struct {
		language string
		want     string
	}{
		{"zh", "- 中文更新"},
		{"zh-Hans", "- 中文更新"},
		{"en-US", "- English update"},
		{"ja-JP", "- 日本語の更新"},
		{"ru-RU", "- Русское обновление"},
		{"fr", "- English update"},
	} {
		if got := selectLocalizedReleaseNotes(notes, test.language); got != test.want {
			t.Errorf("selectLocalizedReleaseNotes(%q) = %q, want %q", test.language, got, test.want)
		}
	}
	if got := selectLocalizedReleaseNotes("- No language headings", "ja"); got != "- No language headings" {
		t.Errorf("plain notes changed: %q", got)
	}
	if got := selectLocalizedReleaseNotes("### English\r\n- One\r\n### 日本語\r\n\r\n## Before you install\r\nTwo", "ja"); got != "- One" {
		t.Errorf("empty section must fall back to English: %q", got)
	}
	if got := selectLocalizedReleaseNotes("### Enhancements\n- One\n### Runtime\n- Two", "en"); !strings.Contains(got, "- Two") {
		t.Errorf("old Markdown headings were treated as locales: %q", got)
	}
}

func TestLocalizedUpdateTransport(t *testing.T) {
	defer setLang(curLang())
	const body = `{"version":"1.2.0","notes":"### English\n- English update\n\n### 日本語\n- 日本語の更新","signature":"sig","deltas":[{"size":31}]}`
	client := &http.Client{Transport: localizedUpdateTransport{testRoundTrip(func(request *http.Request) (*http.Response, error) {
		response := &http.Response{Request: request, Header: http.Header{}, StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
		if request.URL.Host != "cdn.example" {
			response.StatusCode = 302
			response.Header.Set("Location", "https://cdn.example/opaque")
		}
		return response, nil
	})}}
	for _, sample := range []struct{ language, url, want string }{
		{"ja", "https://github.com/" + updateRepo + "/releases/latest/download/update-darwin-universal.json", "- 日本語の更新"},
		{"en", mirrored(updateDownload + "v1.2.0/update-windows-arm64.json"), "- English update"},
		{"ja", updateDownload + "v1.2.0/update-linux-amd64.tar.gz", ""},
	} {
		setLang(sample.language)
		response, err := client.Get(sample.url)
		if err != nil {
			t.Fatal(err)
		}
		raw, err := io.ReadAll(response.Body)
		response.Body.Close()
		if err != nil {
			t.Fatal(err)
		}
		if sample.want == "" {
			if string(raw) != body {
				t.Fatalf("changed archive body: %s", raw)
			}
			continue
		}
		var manifest struct {
			Version, Notes, Signature string
			Deltas                    []struct{ Size int }
		}
		if err := json.Unmarshal(raw, &manifest); err != nil || manifest.Version != "1.2.0" || manifest.Notes != sample.want || manifest.Signature != "sig" || len(manifest.Deltas) != 1 || manifest.Deltas[0].Size != 31 {
			t.Fatalf("localized manifest for %s: %s (%v)", sample.url, raw, err)
		}
	}
}
