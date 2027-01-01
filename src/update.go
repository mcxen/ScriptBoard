// Update source with the tvv.tw GitHub mirror: manifests, archives and
// deltas are fetched through the mirror first and from GitHub when the
// mirror fails, times out or serves a file whose size or Ed25519 signature
// does not match the manifest. mygo verifies the signature again on install.
//
// The design follows the Notes app's update_mirror.go (and Lumiwerk's):
// mygo.Updater reads a GitHub release feed, and a source of our own puts the
// mirror in front of it.
package main

import (
	"bytes"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/netproxy"
	"golang.org/x/mod/semver"
)

// updateAuto uses the mirror for Chinese; the choice is kept in Settings.

const (
	updateRepo      = "mcxen/ScriptBoard"
	updatePublicKey = "7O6VOAAnVCzwDLYnNadP8n2s/vWLjnPjnzXiMX+ubxM=" // = mygo.json updates.publicKey
	updateMirror    = "https://tvv.tw/"
	updateDownload  = "https://github.com/" + updateRepo + "/releases/download/"

	updateSourceAuto   = ""
	updateSourceGitHub = "github"
	updateSourceMirror = "tvv"
)

var updateSourceChoices = []string{updateSourceAuto, updateSourceGitHub, updateSourceMirror}

func updateSourceName(s string) string {
	switch s {
	case updateSourceGitHub:
		return "GitHub"
	case updateSourceMirror:
		return tr("tvv.tw 镜像")
	}
	return tr("自动")
}

// newUpdateHTTPClient returns the HTTP client passed to mygo.Updater.SetHTTPClient
// so manifest checks and archive downloads share proxy and timeout policy.
func newUpdateHTTPClient() *http.Client {
	return &http.Client{
		Timeout:   30 * time.Second,
		Transport: localizedUpdateTransport{netproxy.Transport()},
	}
}

// applyUpdateSource points mygo's updater at the chosen source. Auto uses
// the mirror for Chinese locales only.
func applyUpdateSource(choice string) {
	mygo.Updater.SetHTTPClient(newUpdateHTTPClient())
	useMirror := choice == updateSourceMirror ||
		choice == updateSourceAuto && curLang() == langZH
	// GitHub's default prerelease feed includes alphas and release candidates.
	// Use the same beta selection on both sources.
	if !useMirror && !mygo.Updater.Prereleases() {
		mygo.Updater.SetSource(nil)
		return
	}
	source := newMirrorSource()
	source.githubOnly = !useMirror
	mygo.Updater.SetSource(source)
}

// file is what the last manifest says about one downloadable file.
type mirrorFile struct {
	size      int64
	signature string
}

type mirrorSource struct {
	githubOnly bool
	target     string
	pub        ed25519.PublicKey
	mu         sync.Mutex
	files      map[string]mirrorFile
	// get fetches a URL; replaced by tests.
	get func(ctx context.Context, url string, timeout time.Duration) (io.ReadCloser, error)
}

func newMirrorSource() *mirrorSource {
	key, _ := base64.StdEncoding.DecodeString(updatePublicKey)
	target := runtime.GOOS + "-" + runtime.GOARCH
	if runtime.GOOS == "darwin" {
		target = "darwin-universal"
	}
	return &mirrorSource{target: target, pub: ed25519.PublicKey(key), files: map[string]mirrorFile{}, get: updateHTTPGet}
}

func updateHTTPGet(ctx context.Context, url string, timeout time.Duration) (io.ReadCloser, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		cancel()
		return nil, err
	}
	req.Header.Set("User-Agent", "scriptboard/"+versionString())
	client := newUpdateHTTPClient()
	client.Timeout = 0
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || len(via) >= 10 {
			return errors.New("update: refused redirect")
		}
		return nil
	}
	resp, err := client.Do(req)
	if err != nil {
		cancel()
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		resp.Body.Close()
		cancel()
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return &cancelBody{resp.Body, cancel}, nil
}

type cancelBody struct {
	io.ReadCloser
	cancel context.CancelFunc
}

func (b *cancelBody) Close() error { err := b.ReadCloser.Close(); b.cancel(); return err }

// mirrored is url through the mirror, or "" for URLs outside our releases.
func mirrored(url string) string {
	if !strings.HasPrefix(url, updateDownload) && !strings.HasPrefix(url, "https://api.github.com/repos/"+updateRepo+"/") {
		return ""
	}
	return updateMirror + url
}

// readUpdateJSON tries the mirror first when enabled, then GitHub.
func readUpdateJSON[T any](ctx context.Context, s *mirrorSource, url string, limit int64, dst *T) ([]byte, error) {
	urls := []string{url}
	if !s.githubOnly {
		urls = []string{mirrored(url), url}
	}
	var errs []error
	for _, u := range urls {
		body, err := s.get(ctx, u, 20*time.Second)
		if err == nil {
			var b []byte
			b, err = io.ReadAll(io.LimitReader(body, limit+1))
			body.Close()
			if int64(len(b)) > limit {
				err = fmt.Errorf("%s: response too large", u)
			}
			if err == nil {
				// Keep partially decoded mirror data out of the fallback.
				var decoded T
				if err = json.Unmarshal(b, &decoded); err == nil {
					*dst = decoded
					return b, nil
				}
			}
		}
		log.Printf("scriptboard: update: %v", err)
		errs = append(errs, err)
	}
	return nil, errors.Join(errs...)
}

func (s *mirrorSource) Manifest(ctx context.Context, prereleases bool) (io.ReadCloser, error) {
	var tag string
	if prereleases {
		var err error
		tag, err = s.betaTag(ctx, false)
		if err != nil {
			return nil, err
		}
	} else {
		var latest githubRelease
		if _, err := readUpdateJSON(ctx, s, releaseAPI+"/latest", 1<<20, &latest); err != nil {
			return nil, err
		}
		if latest.Draft || latest.Prerelease || !semver.IsValid(latest.Tag) || semver.Prerelease(latest.Tag) != "" {
			return nil, errors.New("update: no published stable release")
		}
		tag = latest.Tag
	}
	var m struct {
		Version   string `json:"version"`
		URL       string `json:"url"`
		Size      int64  `json:"size"`
		Signature string `json:"signature"`
		Deltas    []struct {
			URL       string `json:"url"`
			Size      int64  `json:"size"`
			Signature string `json:"signature"`
		} `json:"deltas"`
	}
	b, err := readUpdateJSON(ctx, s, updateDownload+tag+"/update-"+s.target+".json", updateManifestSizeLimit, &m)
	if err != nil {
		return nil, err
	}
	if versionTag(m.Version) != tag {
		return nil, errors.New("update: manifest version does not match release tag")
	}
	s.mu.Lock()
	s.files = map[string]mirrorFile{m.URL: {m.Size, m.Signature}}
	for _, d := range m.Deltas {
		s.files[d.URL] = mirrorFile{d.Size, d.Signature}
	}
	s.mu.Unlock()
	return io.NopCloser(bytes.NewReader(b)), nil
}

// Open downloads url through the mirror into a temporary file and checks it
// against the manifest; anything wrong falls back to GitHub.
func (s *mirrorSource) Open(ctx context.Context, url string) (io.ReadCloser, error) {
	if !strings.HasPrefix(url, updateDownload) {
		return nil, errors.New("update: unexpected download URL")
	}
	s.mu.Lock()
	want, known := s.files[url]
	s.mu.Unlock()
	if m := mirrored(url); !s.githubOnly && known && m != "" {
		f, err := s.fetchVerified(ctx, m, want)
		if err == nil {
			return f, nil
		}
		log.Printf("scriptboard: update: mirror failed, using GitHub: %v", err)
	}
	return s.get(ctx, url, 30*time.Minute)
}

func (s *mirrorSource) fetchVerified(ctx context.Context, url string, want mirrorFile) (io.ReadCloser, error) {
	body, err := s.get(ctx, url, 15*time.Minute)
	if err != nil {
		return nil, err
	}
	defer body.Close()
	f, err := os.CreateTemp("", "scriptboard-update-*")
	if err != nil {
		return nil, err
	}
	fail := func(err error) (io.ReadCloser, error) {
		f.Close()
		os.Remove(f.Name())
		return nil, err
	}
	sum := sha256.New()
	n, err := io.Copy(io.MultiWriter(f, sum), io.LimitReader(body, want.size+1))
	if err != nil {
		return fail(err)
	}
	if n != want.size {
		return fail(fmt.Errorf("%s: %d bytes, want %d", url, n, want.size))
	}
	sig, err := base64.StdEncoding.DecodeString(want.signature)
	if err != nil || !ed25519.Verify(s.pub, sum.Sum(nil), sig) {
		return fail(fmt.Errorf("%s: bad signature", url))
	}
	if _, err := f.Seek(0, io.SeekStart); err != nil {
		return fail(err)
	}
	return &tempFile{f}, nil
}

type tempFile struct{ *os.File }

func (t *tempFile) Close() error { err := t.File.Close(); os.Remove(t.File.Name()); return err }
