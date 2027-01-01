package main

import (
	"context"
	"io"
	"strings"
	"testing"
	"time"

	"github.com/egoist/mygo"

	"scriptboard/src/internal/store"
)

func TestBetaUpdatePreference(t *testing.T) {
	for version, want := range map[string]bool{
		"0.3.16": false, "dev": false, "0.3.17-rc.1": false,
		"v0.3.17-beta": true, "0.3.17-beta.1": true,
	} {
		if isBetaVersion(version) != want {
			t.Errorf("beta default for %q should be %t", version, want)
		}
	}

	a := newTestApp(t)
	t.Cleanup(func() {
		mygo.Updater.SetPrereleases(false)
		applyUpdateSource(updateSourceAuto)
	})
	if a.betaUpdates() {
		t.Fatal("unexpected opt-in")
	}
	for _, on := range []bool{true, false} {
		a.setBetaUpdates(on)
		if mygo.Updater.Prereleases() != on {
			t.Fatalf("updater did not switch to beta=%t", on)
		}
		reopened, err := store.Open(a.dataDir)
		if err != nil {
			t.Fatal(err)
		}
		if got := reopened.Settings().BetaUpdates; got == nil || *got != on {
			t.Fatalf("beta=%t not persisted", on)
		}
	}
}

func TestUpdateManifestChannels(t *testing.T) {
	const releases = `[
		{"tag_name":"v0.4.0-beta.2","prerelease":true},
		{"tag_name":"v0.4.0-beta.10","prerelease":true},
		{"tag_name":"v0.4.0-rc.1","prerelease":true},
		{"tag_name":"v0.5.0-beta.1","draft":true},
		{"tag_name":"v9.9.9/invalid"},
		{"tag_name":"v0.3.16"}
	]`
	for _, tc := range []struct {
		name           string
		beta, direct   bool
		response, want string
	}{
		{"stable", false, false, `{"tag_name":"v0.3.16"}`, "v0.3.16"},
		{"mirror fallback", true, false, releases, "v0.4.0-beta.10"},
		{"github only", true, true, releases, "v0.4.0-beta.10"},
		{"graduate", true, true, `[{"tag_name":"v0.4.0-beta.10"},{"tag_name":"v0.4.0"}]`, "v0.4.0"},
		{"reject prerelease on stable", false, false, `{"tag_name":"v0.4.0-beta.1"}`, ""},
		{"no candidates", true, true, `[{"tag_name":"v0.4.0-alpha"},{"tag_name":"v1.0.0","draft":true}]`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newMirrorSource()
			s.githubOnly = tc.direct
			api := releaseAPI + "/latest"
			if tc.beta {
				api = releaseAPI + "?per_page=20&page=1"
			}
			manifest := updateDownload + tc.want + "/update-" + s.target + ".json"
			if !tc.direct {
				manifest = mirrored(manifest)
			}
			var triedMirror bool
			s.get = func(_ context.Context, u string, _ time.Duration) (io.ReadCloser, error) {
				switch u {
				case mirrored(api):
					triedMirror = true
					if tc.beta {
						return io.NopCloser(strings.NewReader("bad gateway")), nil
					}
				case api:
				case manifest:
					return io.NopCloser(strings.NewReader(`{"version":"` + strings.TrimPrefix(tc.want, "v") + `"}`)), nil
				default:
					t.Fatalf("unexpected request: %s", u)
				}
				return io.NopCloser(strings.NewReader(tc.response)), nil
			}
			body, err := s.Manifest(t.Context(), tc.beta)
			if triedMirror == tc.direct {
				t.Fatalf("mirror used = %t", triedMirror)
			}
			if tc.want == "" {
				if err == nil {
					t.Fatal("accepted an ineligible release")
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			body.Close()
		})
	}
}

func TestBetaAPKRequiresMatchingAsset(t *testing.T) {
	s := newMirrorSource()
	s.get = func(_ context.Context, _ string, _ time.Duration) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(`[
			{"tag_name":"v0.4.0-beta.2","assets":[{"name":"scriptboard-0.4.0-beta.2.dmg"}]},
			{"tag_name":"v0.4.0-beta.1","assets":[{"name":"scriptboard-0.4.0-beta.1.apk"}]}
		]`)), nil
	}
	tag, err := s.betaTag(t.Context(), true)
	if err != nil {
		t.Fatal(err)
	}
	if got := apkForTag(tag); got.Version != "0.4.0-beta.1" || got.URL != updateDownload+"v0.4.0-beta.1/scriptboard-0.4.0-beta.1.apk" {
		t.Fatalf("wrong APK: %+v", got)
	}
}

func TestBetaTagChecksNextPageForStableRelease(t *testing.T) {
	s := newMirrorSource()
	s.githubOnly = true
	s.get = func(_ context.Context, url string, _ time.Duration) (io.ReadCloser, error) {
		var page string
		switch url {
		case releaseAPI + "?per_page=20&page=1":
			page = "[" + strings.Repeat(`{"draft":true},`, 19) + `{"tag_name":"v0.4.0-beta.2","prerelease":true}]`
		case releaseAPI + "?per_page=20&page=2":
			page = `[{"tag_name":"v0.4.0"}]`
		default:
			t.Fatalf("unexpected request: %s", url)
		}
		return io.NopCloser(strings.NewReader(page)), nil
	}
	if got, err := s.betaTag(t.Context(), false); err != nil || got != "v0.4.0" {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestStableManifestMustMatchTag(t *testing.T) {
	s := newMirrorSource()
	s.get = func(_ context.Context, url string, _ time.Duration) (io.ReadCloser, error) {
		body := `{"tag_name":"v0.3.16"}`
		if strings.HasSuffix(url, ".json") {
			body = `{"version":"0.4.0-beta.1"}`
		}
		return io.NopCloser(strings.NewReader(body)), nil
	}
	if _, err := s.Manifest(t.Context(), false); err == nil {
		t.Fatal("accepted a beta manifest for a stable release")
	}
}
