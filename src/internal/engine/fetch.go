package engine

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

const (
	fetchTimeout  = 8 * time.Second
	maxFetchBytes = 2 << 20
)

// Expand replaces {start} and {end} in a source URL with the dates of the
// last 30 days, as yyyy-mm-dd.
func Expand(tmpl string, now time.Time) string {
	r := strings.NewReplacer(
		"{start}", now.AddDate(0, 0, -30).Format("2006-01-02"),
		"{end}", now.Format("2006-01-02"),
	)
	return r.Replace(tmpl)
}

// Fetch loads every source at the same time. A source that fails becomes
// {"error": "..."}, so the script can show its fallback instead of the whole
// run failing.
func Fetch(ctx context.Context, client *http.Client, sources map[string]string, now time.Time) map[string]json.RawMessage {
	names := make([]string, 0, len(sources))
	urls := make([]string, 0, len(sources))
	for name, tmpl := range sources {
		names = append(names, name)
		urls = append(urls, Expand(tmpl, now))
	}
	raw := make([]json.RawMessage, len(names))
	var wg sync.WaitGroup
	for i := range names {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			body, err := get(ctx, client, urls[i], nil)
			if err == nil {
				body = unwrapJSON(body)
			}
			switch {
			case err != nil:
				raw[i] = errorJSON(err)
			case !json.Valid(body):
				raw[i] = errorJSON(errors.New("response is not JSON"))
			default:
				raw[i] = body
			}
		}(i)
	}
	wg.Wait()
	out := make(map[string]json.RawMessage, len(names))
	for i, name := range names {
		out[name] = raw[i]
	}
	return out
}

// Offline gives every source the same error, for runs without the network.
func Offline[V any](sources map[string]V) map[string]json.RawMessage {
	out := make(map[string]json.RawMessage, len(sources))
	for name := range sources {
		out[name] = errorJSON(errors.New(offlineWord("")))
	}
	return out
}

// HTTPStatusError records an unsuccessful HTTP response status code.
type HTTPStatusError struct {
	StatusCode int
	Status     string
}

func (e *HTTPStatusError) Error() string { return "HTTP " + e.Status }

func withAttemptTimeout(ctx context.Context, client *http.Client) (context.Context, context.CancelFunc) {
	if client != nil && client.Transport != nil {
		if h, ok := client.Transport.(interface{ HandlesPerAttemptTimeout() bool }); ok && h.HandlesPerAttemptTimeout() {
			return ctx, func() {}
		}
	}
	return context.WithTimeout(ctx, fetchTimeout)
}

func get(ctx context.Context, client *http.Client, url string, header map[string]string) ([]byte, error) {
	if client == nil {
		client = http.DefaultClient
	}
	ctx, cancel := withAttemptTimeout(ctx, client)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, &HTTPStatusError{StatusCode: resp.StatusCode, Status: resp.Status}
	}
	return io.ReadAll(io.LimitReader(resp.Body, maxFetchBytes))
}

func errorJSON(err error) json.RawMessage {
	b, _ := json.Marshal(map[string]string{"error": err.Error()})
	return b
}

// unwrapJSON extracts the JSON object/array from JS variable assignment responses
// such as `var quote_json = {...};` used by financial quote feeds (e.g. jijinhao).
func unwrapJSON(body []byte) []byte {
	trimmed := bytes.TrimSpace(body)
	if len(trimmed) == 0 || json.Valid(trimmed) {
		return body
	}
	if bytes.HasPrefix(trimmed, []byte("var ")) {
		if eq := bytes.IndexByte(trimmed, '='); eq > 0 {
			cand := bytes.TrimSpace(trimmed[eq+1:])
			cand = bytes.TrimSuffix(cand, []byte(";"))
			cand = bytes.TrimSpace(cand)
			if json.Valid(cand) {
				return cand
			}
		}
	}
	return body
}

// SourceCache is the cache the host keeps of sources' responses: the latest of
// each URL, and a history of them.
type SourceCache interface {
	Get(url string) (CachedBody, bool)
	Put(url string, body []byte, at time.Time)
	History(url string, limit int) []CachedBody
}

// CachedBody is a response, and when it was fetched.
type CachedBody struct {
	At   time.Time
	Body []byte
}

// SourceInfo says where a source's data came from, so that a script can show
// that it is old or came from a fallback: ctx.sourceInfo[name].
type SourceInfo struct {
	// At is when the data was fetched, in Unix milliseconds.
	At int64 `json:"t"`
	// Cached: the data is from the cache, not from a request made now.
	Cached bool `json:"cached"`
	// Stale: the cache stood in for a request that failed or was not allowed
	// (offline mode), so the data may be old.
	Stale bool `json:"stale"`
	// Used is the index of the request that answered: 0 is the main one,
	// 1 the first fallback, and so on.
	Used int `json:"used,omitempty"`
	// Error is why the request failed or was not made.
	Error string `json:"error,omitempty"`
}

// HistoryPoint is one response a source gave, and when: ctx.history[name].
type HistoryPoint struct {
	T int64           `json:"t"`
	V json.RawMessage `json:"v"`
}

// FetchOptions say how sources are loaded.
type FetchOptions struct {
	CustomFetcher func(ctx context.Context, fn string, args map[string]any) ([]byte, error)
	// Cache keeps the responses; nil is no cache.
	Cache SourceCache
	// TTL: a cached response younger than this is used without a request, so
	// that opening a card again does not ask the network again. 0 always asks.
	TTL time.Duration
	// Offline: no request is made; the cache answers, or the source has an error.
	Offline bool
	// Force asks the network whatever the TTL: the user pressed refresh.
	Force bool
	// ForceOnly overrides Force per source when set.
	ForceOnly map[string]bool
	// Headers are the request headers of each source, by name (a script's
	// sourceHeaders).
	Headers map[string]map[string]string
	// LiveTTL replaces TTL for the named sources: a live source counts as fresh
	// for less than its interval, so that each run asks it again (Meta.LiveTTL).
	LiveTTL map[string]time.Duration
	// Lang is the language of the messages a source's error carries: "zh", "en",
	// "ja", or "ru"; anything else falls back to English.
	Lang string
	// CacheSalt isolates cached responses when host credential revisions change.
	CacheSalt string
}

// offlineWord is why a source gave no request: the app is offline.
func offlineWord(lang string) string {
	switch lang {
	case "zh":
		return "离线模式"
	case "ja":
		return "オフラインモード"
	case "ru":
		return "автономный режим"
	default:
		return "offline mode"
	}
}

// offlineNothing is the error of a source that is offline with nothing saved.
func offlineNothing(lang string) string {
	switch lang {
	case "zh":
		return "离线模式，没有缓存的数据"
	case "ja":
		return "オフラインモード：キャッシュされたデータがありません"
	case "ru":
		return "автономный режим: нет кэшированных данных"
	default:
		return "offline mode: nothing cached"
	}
}

// FetchCached loads every source at the same time, through the cache. For each:
//
//   - offline, the cached response, or an error when there is none;
//   - a cached response younger than the TTL, as it is;
//   - otherwise a request, cached when it works; when it fails, the cached
//     response if there is one, marked stale, and the error if not.
//
// A source that fails with nothing cached becomes {"error": "..."}, as in Fetch.
func FetchCached(ctx context.Context, client *http.Client, sources map[string]string, now time.Time, opt FetchOptions) (map[string]json.RawMessage, map[string]SourceInfo) {
	reqs := make(map[string]Request, len(sources))
	for name, tmpl := range sources {
		reqs[name] = Request{Method: http.MethodGet, URL: Expand(tmpl, now)}
	}
	return FetchRequests(ctx, client, reqs, now, opt)
}

// FetchRequests loads every request at the same time, through the cache, as
// FetchCached does. A request's headers from opt.Headers join its own.
func FetchRequests(ctx context.Context, client *http.Client, reqs map[string]Request, now time.Time, opt FetchOptions) (map[string]json.RawMessage, map[string]SourceInfo) {
	names := make([]string, 0, len(reqs))
	for name := range reqs {
		names = append(names, name)
	}
	raw := make([]json.RawMessage, len(names))
	info := make([]SourceInfo, len(names))
	var wg sync.WaitGroup
	for i := range names {
		r := reqs[names[i]]
		if len(opt.Headers[names[i]]) > 0 {
			mergeHeaders := func(dst map[string]string) map[string]string {
				merged := map[string]string{}
				for k, v := range dst {
					merged[k] = v
				}
				for k, v := range opt.Headers[names[i]] {
					merged[k] = v
				}
				return merged
			}
			r.Headers = mergeHeaders(r.Headers)
			for j := range r.Fallbacks {
				r.Fallbacks[j].Headers = mergeHeaders(r.Fallbacks[j].Headers)
			}
		}
		o := opt
		if opt.ForceOnly != nil {
			o.Force = opt.ForceOnly[names[i]]
		}
		if ttl, ok := opt.LiveTTL[names[i]]; ok {
			o.TTL = ttl
		}
		if r.TTL > 0 {
			o.TTL = r.TTL
		}
		wg.Add(1)
		go func(i int, r Request, o FetchOptions) {
			defer wg.Done()
			raw[i], info[i] = fetchOne(ctx, client, r, now, o)
		}(i, r, o)
	}
	wg.Wait()
	bodies := make(map[string]json.RawMessage, len(names))
	infos := make(map[string]SourceInfo, len(names))
	for i, name := range names {
		bodies[name], infos[name] = raw[i], info[i]
	}
	return bodies, infos
}

func fetchOne(ctx context.Context, client *http.Client, r Request, now time.Time, opt FetchOptions) (json.RawMessage, SourceInfo) {
	key := r.CacheKey()
	if opt.CacheSalt != "" {
		key += "\n#salt=" + opt.CacheSalt
	}
	var cached CachedBody
	var have bool
	if opt.Cache != nil {
		cached, have = opt.Cache.Get(key)
	}
	fromCache := func(stale bool, why error) (json.RawMessage, SourceInfo) {
		in := SourceInfo{At: cached.At.UnixMilli(), Cached: true, Stale: stale}
		if why != nil {
			in.Error = why.Error()
		}
		return cached.Body, in
	}
	if opt.Offline {
		if have {
			return fromCache(true, errors.New(offlineWord(opt.Lang)))
		}
		err := errors.New(offlineNothing(opt.Lang))
		return errorJSON(err), SourceInfo{Error: err.Error()}
	}
	if !opt.Force && opt.TTL > 0 && have && now.Sub(cached.At) < opt.TTL {
		return fromCache(false, nil)
	}
	body, used, err := doRequest(ctx, client, r, opt)
	if err != nil {
		if have {
			return fromCache(true, err)
		}
		return errorJSON(err), SourceInfo{Error: err.Error()}
	}
	if opt.Cache != nil {
		opt.Cache.Put(key, body, now)
	}
	return body, SourceInfo{At: now.UnixMilli(), Used: used}
}

func doRequest(ctx context.Context, client *http.Client, r Request, opt FetchOptions) ([]byte, int, error) {
	if r.CustomFetch != nil {
		if opt.CustomFetcher == nil {
			return nil, 0, errors.New("custom source fetcher unavailable")
		}
		raw, err := opt.CustomFetcher(ctx, r.CustomFetch.Fetch, r.CustomFetch.Args)
		if err != nil {
			return nil, 0, err
		}
		if !json.Valid(raw) {
			return nil, 0, errors.New("source fetcher returned non-JSON")
		}
		return raw, 0, nil
	}
	tryOne := func(req Request) ([]byte, error) {
		var body []byte
		var err error
		if req.Paging != nil {
			body, err = fetchPaged(ctx, client, req)
		} else {
			body, err = send(ctx, client, req)
		}
		if err == nil {
			body = unwrapJSON(body)
		}
		if err == nil && !json.Valid(body) {
			err = errors.New("response is not JSON")
		}
		return body, err
	}
	candidates := r.Requests()
	var lastBody []byte
	var lastUsed int
	var lastErr error
	for i, req := range candidates {
		body, err := tryOne(req)
		if err != nil {
			if lastErr == nil {
				lastErr = err
			}
			continue
		}
		// When fallbacks are configured and this candidate returned an API-level
		// error payload (e.g. {"error":"..."} or {"code":500}), keep trying the
		// remaining fallbacks; if none works, still return this JSON body so the
		// script can inspect it.
		if len(candidates) > 1 && isAPIErrorPayload(body) {
			if lastBody == nil {
				lastBody, lastUsed = body, i
			}
			continue
		}
		return body, i, nil
	}
	if lastBody != nil {
		return lastBody, lastUsed, nil
	}
	return nil, 0, lastErr
}

// isAPIErrorPayload reports whether a JSON response looks like an application
// error wrapper with no data, so that a configured fallback is given a chance.
func isAPIErrorPayload(body []byte) bool {
	var obj map[string]json.RawMessage
	if json.Unmarshal(body, &obj) != nil {
		return false
	}
	if rawErr, ok := obj["error"]; ok {
		var s string
		if json.Unmarshal(rawErr, &s) == nil && s != "" {
			return true
		}
		if string(rawErr) != "null" && string(rawErr) != "false" && string(rawErr) != `""` {
			return true
		}
	}
	if rawCode, ok := obj["code"]; ok {
		var code float64
		if json.Unmarshal(rawCode, &code) == nil && code != 0 && code != 200 {
			if d, hasData := obj["data"]; !hasData || string(d) == "null" {
				return true
			}
		}
	}
	return false
}

// HistoryOf is the history of the sources a script asked for (the names in
// want), each as its responses with their times, the oldest first, at most
// limit of the newest. A name that is not one of the script's sources is
// ignored.
func HistoryOf(cache SourceCache, sources map[string]string, want []string, limit int, now time.Time) map[string][]HistoryPoint {
	out := map[string][]HistoryPoint{}
	if cache == nil {
		return out
	}
	for _, name := range want {
		tmpl, ok := sources[name]
		if !ok {
			continue
		}
		key := Expand(tmpl, now)
		var pts []HistoryPoint
		for _, e := range cache.History(key, limit) {
			pts = append(pts, HistoryPoint{T: e.At.UnixMilli(), V: e.Body})
		}
		if len(pts) > 0 {
			if latest, ok := cache.Get(key); ok && latest.At.UnixMilli() > pts[len(pts)-1].T {
				pts = append(pts, HistoryPoint{T: latest.At.UnixMilli(), V: latest.Body})
				if limit > 0 && len(pts) > limit {
					pts = pts[len(pts)-limit:]
				}
			}
		}
		out[name] = pts
	}
	return out
}
