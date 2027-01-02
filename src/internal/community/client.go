// Package community is the app's client for ScriptBoard's open GitHub-backed
// widget marketplace. Anyone can browse, search, install, and publish .js or
// .bar widgets without logging in.
package community

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"scriptboard/src/internal/sba"

	"golang.org/x/mod/semver"
)

// DefaultBaseURL is the official ScriptBoard open community market gateway.
const DefaultBaseURL = "https://scriptboard.pages.dev"

// DefaultRepo is the public GitHub repository backing the official market.
const DefaultRepo = "mcxen/ScriptBoard-Market"

const OfficialRepoURL = "https://github.com/" + DefaultRepo
const StaticAssetsURL = "https://b.xpai.uk/ScriptBoard-Market"

// Widget is one widget entry in the market index.
type Widget struct {
	// Derived for an opened SBA, never copied back into a publication manifest.
	SBAListing     *SBAListing `json:"-"`
	ID             string      `json:"id"`
	Kind           string      `json:"kind"` // "js" or "bar"
	Name           string      `json:"name"`
	Version        string      `json:"version"`
	MinAppVersion  string      `json:"minAppVersion,omitempty"`
	Author         string      `json:"author"`
	Category       string      `json:"category"`
	Platforms      []string    `json:"platforms,omitempty"`
	MenuOnly       bool        `json:"menuOnly,omitempty"`
	Icon           string      `json:"icon"`
	Description    string      `json:"description"`
	Permissions    []string    `json:"permissions,omitempty"`
	File           string      `json:"file,omitempty"`
	SHA256         string      `json:"sha256,omitempty"`
	Preview        string      `json:"preview,omitempty"`
	PreviewDark    string      `json:"preview_dark,omitempty"`
	PreviewURL     string      `json:"preview_url,omitempty"`
	PreviewDarkURL string      `json:"preview_dark_url,omitempty"`
	CreatedAt      int64       `json:"created_at"`
	UpdatedAt      int64       `json:"updated_at"`
	GitHubURL      string      `json:"github_url,omitempty"`
}

// NormalizeSemver ensures a version string starts with "v" when valid semver.
func NormalizeSemver(v string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return ""
	}
	if !strings.HasPrefix(v, "v") {
		v = "v" + v
	}
	if !semver.IsValid(v) {
		return ""
	}
	return v
}

// AppVersionCompatible reports whether current satisfies minRequired.
// Empty requirements and "dev" builds are always treated as compatible.
func AppVersionCompatible(current, minRequired string) bool {
	want := NormalizeSemver(minRequired)
	if want == "" {
		return true
	}
	cur := strings.TrimSpace(current)
	if cur == "" || strings.EqualFold(cur, "dev") {
		return true
	}
	have := NormalizeSemver(cur)
	if have == "" {
		return true
	}
	return semver.Compare(have, want) >= 0
}

// IndexResponse is returned by GET /api/market/index (or raw index.json).
type IndexResponse struct {
	Version   int      `json:"version"`
	Repo      string   `json:"repo"`
	Branch    string   `json:"branch,omitempty"`
	UpdatedAt int64    `json:"updated_at"`
	FetchedAt int64    `json:"fetched_at,omitempty"`
	Widgets   []Widget `json:"widgets"`
}

// WidgetDetail is returned by GET /api/market/widgets/{id}.
type WidgetDetail struct {
	SBA       *SBAContent     `json:"sba,omitempty"`
	Manifest  Widget          `json:"manifest"`
	Source    string          `json:"source"`
	Readme    string          `json:"readme,omitempty"`
	Changelog string          `json:"changelog,omitempty"`
	Mock      json.RawMessage `json:"mock,omitempty"`
	GitHubURL string          `json:"github_url,omitempty"`
}

// PublishRequest is the zero-login payload sent to POST /api/market/publish.
type PublishRequest struct {
	ID             string          `json:"id,omitempty"`
	Kind           string          `json:"kind"` // "js" or "bar"
	Name           string          `json:"name"`
	Version        string          `json:"version,omitempty"`
	Author         string          `json:"author,omitempty"`
	Category       string          `json:"category,omitempty"`
	Icon           string          `json:"icon,omitempty"`
	Description    string          `json:"description,omitempty"`
	Source         string          `json:"source"`
	Readme         string          `json:"readme,omitempty"`
	Changelog      string          `json:"changelog,omitempty"`
	Mock           json.RawMessage `json:"mock,omitempty"`
	PreviewPNG     string          `json:"preview_png,omitempty"`
	PreviewDarkPNG string          `json:"preview_dark_png,omitempty"`
}

// PublishResult is returned by POST /api/market/publish.
type PublishResult struct {
	OK        bool   `json:"ok"`
	ID        string `json:"id"`
	Mode      string `json:"mode"` // "direct" or "pr"
	Widget    Widget `json:"widget"`
	GitHubURL string `json:"github_url,omitempty"`
	CommitURL string `json:"commit_url,omitempty"`
	PRURL     string `json:"pr_url,omitempty"`
	Message   string `json:"message,omitempty"`
}

// Client talks to a ScriptBoard community market gateway (or directly reads a
// public GitHub repository URL like https://github.com/owner/repo).
type Client struct {
	BaseURL string
	HTTP    *http.Client
	// RawBaseURL optionally overrides "https://raw.githubusercontent.com" (primarily for tests).
	RawBaseURL string
}

var sharedCommunityTransport = &http.Transport{
	Proxy:                 http.ProxyFromEnvironment,
	MaxIdleConns:          32,
	MaxIdleConnsPerHost:   8,
	IdleConnTimeout:       60 * time.Second,
	TLSHandshakeTimeout:   8 * time.Second,
	ResponseHeaderTimeout: 15 * time.Second,
	ForceAttemptHTTP2:     true,
}

// New returns a client for baseURL. A trailing slash is dropped.
func New(baseURL string) *Client {
	return &Client{
		BaseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		HTTP: &http.Client{
			Timeout:   20 * time.Second,
			Transport: sharedCommunityTransport,
		},
	}
}

func (c *Client) rawHost() string {
	if s := strings.TrimRight(strings.TrimSpace(c.RawBaseURL), "/"); s != "" {
		return s
	}
	return "https://raw.githubusercontent.com"
}

// Configured reports whether a community address is set.
func (c *Client) Configured() bool { return c.BaseURL != "" }

// githubRepo extracts "owner/repo" when BaseURL points directly to a GitHub
// repository (e.g. https://github.com/mcxen/ScriptBoard-Market).
func (c *Client) githubRepo() (string, bool) {
	u, err := url.Parse(c.BaseURL)
	if err != nil || !strings.EqualFold(u.Host, "github.com") {
		return "", false
	}
	parts := strings.Split(strings.Trim(u.Path, "/"), "/")
	if len(parts) < 2 || parts[0] == "" || parts[1] == "" {
		return "", false
	}
	return parts[0] + "/" + strings.TrimSuffix(parts[1], ".git"), true
}

// CanPublish reports whether this source supports direct zero-login publishing.
// Direct GitHub repo URLs are read-only; gateway URLs support publishing.
func (c *Client) CanPublish() bool {
	if !c.Configured() {
		return false
	}
	_, isRawRepo := c.githubRepo()
	return !isRawRepo
}

func (c *Client) readRepo() (string, bool) {
	if c.BaseURL == DefaultBaseURL {
		return DefaultRepo, true
	}
	return c.githubRepo()
}

func (c *Client) decorateGitHubWidget(w *Widget, repo string) {
	if w.GitHubURL == "" {
		w.GitHubURL = "https://github.com/" + repo + "/tree/main/widgets/" + w.ID
	}
	baseRaw := c.rawHost() + "/" + repo + "/main/widgets/" + url.PathEscape(w.ID)
	if w.Preview != "" && w.PreviewURL == "" {
		w.PreviewURL = baseRaw + "/" + url.PathEscape(w.Preview)
	}
	if w.PreviewDark != "" && w.PreviewDarkURL == "" {
		w.PreviewDarkURL = baseRaw + "/" + url.PathEscape(w.PreviewDark)
	}
}

func populateIndexSBAListing(raw json.RawMessage, w *Widget) {
	var env struct {
		Format        string           `json:"format"`
		FormatVersion int              `json:"formatVersion"`
		Entry         string           `json:"entry"`
		HostAPI       *RuntimeAPI      `json:"hostApi"`
		Presentation  *SBAPresentation `json:"presentation"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return
	}
	if env.Format != sba.Format || env.FormatVersion != sba.Version || env.Entry != sba.ModelFile {
		return
	}
	hostAPI := RuntimeAPI{Min: 1}
	if env.HostAPI != nil && env.HostAPI.Min > 0 {
		hostAPI = *env.HostAPI
	}
	file := w.File
	if file == "" {
		if w.Kind == "bar" {
			file = "widget.bar"
		} else {
			file = "widget.js"
		}
	}
	c := SBAContent{
		Manifest: SBAManifest{
			Widget:        *w,
			Presentation:  env.Presentation,
			Format:        env.Format,
			FormatVersion: env.FormatVersion,
			Entry:         env.Entry,
			HostAPI:       hostAPI,
		},
		Definition: sba.Native(w.Kind, file),
	}
	if err := c.validateMetadata(); err != nil {
		return
	}
	listing := c.Listing()
	w.SBAListing = &listing
}

func decodeIndexJSON(data []byte) (IndexResponse, error) {
	var raw struct {
		Version   int               `json:"version"`
		Repo      string            `json:"repo"`
		Branch    string            `json:"branch,omitempty"`
		UpdatedAt int64             `json:"updated_at"`
		FetchedAt int64             `json:"fetched_at,omitempty"`
		Widgets   []json.RawMessage `json:"widgets"`
	}
	if err := json.Unmarshal(data, &raw); err != nil {
		return IndexResponse{}, err
	}
	out := IndexResponse{
		Version:   raw.Version,
		Repo:      raw.Repo,
		Branch:    raw.Branch,
		UpdatedAt: raw.UpdatedAt,
		FetchedAt: raw.FetchedAt,
		Widgets:   make([]Widget, 0, len(raw.Widgets)),
	}
	for _, item := range raw.Widgets {
		var w Widget
		if err := json.Unmarshal(item, &w); err != nil {
			return IndexResponse{}, err
		}
		populateIndexSBAListing(item, &w)
		out.Widgets = append(out.Widgets, w)
	}
	return out, nil
}

// List fetches the market catalog index.
func (c *Client) List(ctx context.Context) (IndexResponse, error) {
	if repo, ok := c.readRepo(); ok {
		rawURL := c.rawHost() + "/" + repo + "/main/index.json"
		data, err := c.fetchURL(ctx, http.MethodGet, rawURL, nil, "application/json")
		if err != nil {
			return IndexResponse{}, err
		}
		out, err := decodeIndexJSON(data)
		if err != nil {
			return out, err
		}
		if out.Repo == "" {
			out.Repo = repo
		}
		for i := range out.Widgets {
			c.decorateGitHubWidget(&out.Widgets[i], repo)
		}
		return out, nil
	}
	var raw json.RawMessage
	if err := c.do(ctx, http.MethodGet, "/api/market/index", nil, &raw); err != nil {
		return IndexResponse{}, err
	}
	return decodeIndexJSON(raw)
}

// Get fetches a widget's manifest, full source code (.js or .bar), and optional
// README / CHANGELOG / mock.json in parallel.
func (c *Client) Get(ctx context.Context, id string) (WidgetDetail, error) {
	return c.getWidget(ctx, id, true)
}

// GetForInstall fetches a widget's manifest and source code (skipping README
// and CHANGELOG on raw GitHub repositories for faster installation/updates).
func (c *Client) GetForInstall(ctx context.Context, id string) (WidgetDetail, error) {
	return c.getWidget(ctx, id, false)
}

func (c *Client) getWidget(ctx context.Context, id string, includeDocs bool) (WidgetDetail, error) {
	var out WidgetDetail
	id = strings.TrimSpace(id)
	if id == "" {
		return out, errors.New("组件 ID 不能为空")
	}
	if repo, ok := c.readRepo(); ok {
		base := c.rawHost() + "/" + repo + "/main/widgets/" + url.PathEscape(id)
		mData, err := c.fetchURL(ctx, http.MethodGet, base+"/manifest.json", nil, "application/json")
		if err != nil {
			return out, err
		}
		if err := json.Unmarshal(mData, &out.Manifest); err != nil {
			return out, err
		}
		var sbaMeta SBAManifest
		// An SBA release must never fall back to importing a bare provider.
		// Old market manifests have no package header.
		var header struct {
			Format        string
			FormatVersion int
			Entry         string
		}
		if err := json.Unmarshal(mData, &header); err != nil {
			return out, err
		}
		isSBA := header.Format == sba.Format || header.Entry == sba.ModelFile
		if isSBA {
			if err := strictJSON(mData, &sbaMeta); err != nil {
				return out, fmt.Errorf("manifest.json: %w", err)
			}
			if header.Format != sba.Format || header.FormatVersion != sba.Version || header.Entry != sba.ModelFile {
				return out, errors.New("unsupported SBA format, version or entry")
			}
		}

		file := out.Manifest.File
		if file == "" {
			if out.Manifest.Kind == "bar" {
				file = "widget.bar"
			} else {
				file = "widget.js"
			}
		}

		// Stage 2: fetch source, SBA IR (when SBA package), and optional auxiliary files concurrently.
		var (
			wg      sync.WaitGroup
			srcData []byte
			srcErr  error
			irData  []byte
			irErr   error
			rmData  []byte
			clData  []byte
			mkData  []byte
		)
		wg.Add(1)
		go func() {
			defer wg.Done()
			srcData, srcErr = c.fetchURL(ctx, http.MethodGet, base+"/"+url.PathEscape(file), nil, "text/plain, */*")
		}()
		if isSBA {
			wg.Add(1)
			go func() {
				defer wg.Done()
				irData, irErr = c.fetchURL(ctx, http.MethodGet, base+"/"+url.PathEscape(sba.ModelFile), nil, "application/json, */*")
			}()
		}
		if includeDocs {
			wg.Add(3)
			go func() {
				defer wg.Done()
				if d, err := c.fetchURL(ctx, http.MethodGet, base+"/README.md", nil, "text/plain, */*"); err == nil {
					rmData = d
				}
			}()
			go func() {
				defer wg.Done()
				if d, err := c.fetchURL(ctx, http.MethodGet, base+"/CHANGELOG.md", nil, "text/plain, */*"); err == nil {
					clData = d
				}
			}()
			go func() {
				defer wg.Done()
				if d, err := c.fetchURL(ctx, http.MethodGet, base+"/mock.json", nil, "application/json, */*"); err == nil && json.Valid(d) {
					mkData = d
				}
			}()
		}
		wg.Wait()
		if srcErr != nil {
			return out, srcErr
		}
		out.Source = string(srcData)
		if isSBA {
			if irErr != nil {
				return out, fmt.Errorf("%s: %w", sba.ModelFile, irErr)
			}
			var def sba.Definition
			if err := strictJSON(irData, &def); err != nil {
				return out, fmt.Errorf("%s: %w", sba.ModelFile, err)
			}
			sbaContent := SBAContent{
				Manifest:       sbaMeta,
				Definition:     def,
				ProviderSource: string(srcData),
			}
			if err := sbaContent.validate(); err != nil {
				return out, err
			}
			kind, runtimeSrc, err := sbaContent.runtimeSource()
			if err != nil {
				return out, err
			}
			out.Source = runtimeSrc
			out.Manifest.Kind = kind
			out.SBA = &sbaContent
			listing := sbaContent.Listing()
			out.Manifest.SBAListing = &listing
		}
		if len(rmData) > 0 {
			out.Readme = string(rmData)
		}
		if len(clData) > 0 {
			out.Changelog = string(clData)
		}
		if len(mkData) > 0 {
			out.Mock = json.RawMessage(mkData)
		}
		c.decorateGitHubWidget(&out.Manifest, repo)
		out.GitHubURL = out.Manifest.GitHubURL
		return out, nil
	}
	if err := c.do(ctx, http.MethodGet, "/api/market/widgets/"+url.PathEscape(id), nil, &out); err != nil {
		return out, err
	}
	return out, nil
}

// SnapshotZip downloads a pre-packaged offline market snapshot archive if provided by the server/repo.
func (c *Client) SnapshotZip(ctx context.Context) ([]byte, error) {
	if !c.Configured() {
		return nil, errors.New("还没有设置社区地址")
	}
	if repo, ok := c.readRepo(); ok {
		rawURL := c.rawHost() + "/" + repo + "/main/market-snapshot.zip"
		return c.fetchURL(ctx, http.MethodGet, rawURL, nil, "application/zip, application/octet-stream, */*")
	}
	return c.fetchURL(ctx, http.MethodGet, c.BaseURL+"/api/market/snapshot.zip", nil, "application/zip, application/octet-stream, */*")
}

// FetchBytes downloads a raw asset (such as a preview PNG) up to 2 MB.
func (c *Client) FetchBytes(ctx context.Context, targetURL string) ([]byte, error) {
	return c.fetchURL(ctx, http.MethodGet, targetURL, nil, "image/png, image/*, */*")
}

// Publish directly publishes a .js or .bar widget to the open market without
// requiring login or a manual PR.
func (c *Client) Publish(ctx context.Context, req PublishRequest) (PublishResult, error) {
	var out PublishResult
	if !c.CanPublish() {
		return out, errors.New("当前社区源为只读 GitHub 仓库，请使用开放市场网关地址发布")
	}
	if err := c.do(ctx, http.MethodPost, "/api/market/publish", req, &out); err != nil {
		return out, err
	}
	return out, nil
}

func (c *Client) do(ctx context.Context, method, path string, body, out any) error {
	if !c.Configured() {
		return errors.New("还没有设置社区地址")
	}
	var payload []byte
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			return err
		}
		payload = b
	}
	raw, err := c.fetchURL(ctx, method, c.BaseURL+path, payload, "application/json")
	if err != nil {
		return err
	}
	if out != nil {
		return json.Unmarshal(raw, out)
	}
	return nil
}

func (c *Client) fetchURL(ctx context.Context, method, targetURL string, body []byte, accept string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var rd io.Reader
	if body != nil {
		rd = bytes.NewReader(body)
	}
	req, err := http.NewRequestWithContext(ctx, method, targetURL, rd)
	if err != nil {
		return nil, err
	}
	if body != nil {
		req.Header.Set("content-type", "application/json")
	}
	if accept != "" {
		req.Header.Set("accept", accept)
	}
	httpClient := c.HTTP
	if httpClient == nil {
		httpClient = &http.Client{Timeout: 25 * time.Second}
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("连不上社区：%w", err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 300 {
		var e struct {
			Error string `json:"error"`
		}
		if json.Unmarshal(data, &e) == nil && e.Error != "" {
			return nil, errors.New(e.Error)
		}
		return nil, fmt.Errorf("社区返回 %s", resp.Status)
	}
	return data, nil
}
