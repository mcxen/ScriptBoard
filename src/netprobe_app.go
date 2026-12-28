package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/netprobe"
)

type netProbeCache struct {
	mu      sync.Mutex
	entries map[string]netProbeEntry
}

type netProbeEntry struct {
	at   time.Time
	data map[string]any
	err  string
}

const (
	netProbeTTL      = 60 * time.Second
	netProbeErrorTTL = 15 * time.Second
)

func netProbeKey(cfg engine.NetProbeConfig) string {
	rounds := cfg.Rounds
	if rounds <= 0 {
		rounds = 12
	}
	return fmt.Sprintf("r=%d|risk=%v|split=%v", rounds, cfg.WantRisk(), cfg.WantSplit())
}

func (a *app) probeClient() *http.Client {
	a.netProbe.mu.Lock()
	defer a.netProbe.mu.Unlock()
	if a.probeHTTP == nil {
		a.probeHTTP = netprobe.NewClient(10 * time.Second)
	}
	return a.probeHTTP
}

func (a *app) readDiskNetProbe(key string) (map[string]any, time.Time, bool) {
	if a.cache == nil {
		return nil, time.Time{}, false
	}
	e, ok := a.cache.Get("netprobe:" + key)
	if !ok || len(e.Body) == 0 {
		return nil, time.Time{}, false
	}
	var data map[string]any
	if err := json.Unmarshal(e.Body, &data); err != nil || len(data) == 0 {
		return nil, time.Time{}, false
	}
	if errMsg, _ := data["error"].(string); errMsg != "" {
		return nil, time.Time{}, false
	}
	return data, e.At, true
}

func (a *app) writeDiskNetProbe(key string, data map[string]any, at time.Time) {
	if a.cache == nil || len(data) == 0 {
		return
	}
	if errMsg, _ := data["error"].(string); errMsg != "" {
		return
	}
	if b, err := json.Marshal(data); err == nil {
		_ = a.cache.Put("netprobe:"+key, b, at)
	}
}

// sampleNetProbeData returns a representative offline/first-boot probe snapshot
// so IP & Network widgets never render an empty "--" wide card before live data arrives.
func sampleNetProbeData(now time.Time) map[string]any {
	return map[string]any{
		"fetchedAt": now.UnixMilli(),
		"stale":     true,
		"hero": map[string]any{
			"ip":          "39.180.138.19",
			"countryCode": "cn",
			"country":     "China",
			"region":      "Zhejiang",
			"city":        "Hangzhou",
			"isp":         "China Mobile",
			"geoZh":       "中国 浙江 杭州 移动",
			"geoEn":       "China Zhejiang Hangzhou China Mobile",
			"source":      "示例 · Sample",
			"propertyZh":  "家庭宽带 (ISP)",
			"propertyEn":  "Residential (ISP)",
			"risk": map[string]any{
				"ip":             "39.180.138.19",
				"cidr":           "39.180.138.0/24",
				"asn":            56041,
				"asOrganization": "China Mobile Communications Corporation",
				"company_type":   "isp",
				"isResidential":  true,
				"is_datacenter":  false,
				"abuser_score":   "0.0008 (Low)",
				"timezone":       "Asia/Shanghai",
			},
		},
		"exits": []any{
			map[string]any{
				"ip": "39.180.138.19", "countryCode": "cn", "geoZh": "中国 浙江 杭州 移动", "geoEn": "China Zhejiang Hangzhou",
				"isp": "China Mobile", "propertyZh": "家庭宽带 (ISP)", "propertyEn": "Residential (ISP)",
				"count": 2, "sites": []string{"百度", "淘宝"},
			},
			map[string]any{
				"ip": "54.65.230.180", "countryCode": "jp", "geoZh": "日本 东京 AWS", "geoEn": "Japan Tokyo AWS",
				"isp": "Amazon AWS", "propertyZh": "机房线路 (Hosting)", "propertyEn": "Datacenter (Hosting)",
				"count": 4, "sites": []string{"Google", "GitHub", "ChatGPT", "Claude"},
			},
		},
		"probes": []any{
			map[string]any{"name": "字节跳动", "enName": "ByteDance", "icon": "bytedance", "flag": "cn", "tag": "domestic", "medianMs": 19, "minMs": 17, "maxMs": 22, "success": 12, "total": 12, "dots": []int{19, 18, 20, 19, 21, 18, 19, 17, 20, 19, 18, 22}},
			map[string]any{"name": "淘宝", "enName": "Taobao", "icon": "taobao", "flag": "cn", "tag": "domestic", "medianMs": 34, "minMs": 31, "maxMs": 39, "success": 12, "total": 12, "dots": []int{34, 33, 36, 35, 32, 34, 38, 33, 35, 31, 34, 39}},
			map[string]any{"name": "微信", "enName": "WeChat", "icon": "weixin", "flag": "cn", "tag": "domestic", "medianMs": 30, "minMs": 25, "maxMs": 36, "success": 12, "total": 12, "dots": []int{30, 28, 31, 29, 32, 27, 30, 34, 25, 31, 30, 36}},
			map[string]any{"name": "GitHub", "enName": "GitHub", "icon": "github", "tag": "international", "medianMs": 53, "minMs": 49, "maxMs": 62, "success": 12, "total": 12, "dots": []int{53, 55, 51, 54, 58, 52, 49, 53, 56, 51, 54, 62}},
			map[string]any{"name": "Cloudflare", "enName": "Cloudflare", "icon": "cloudflare", "tag": "international", "medianMs": 48, "minMs": 42, "maxMs": 56, "success": 12, "total": 12, "dots": []int{48, 45, 50, 47, 52, 44, 49, 42, 51, 46, 48, 56}},
			map[string]any{"name": "YouTube", "enName": "YouTube", "icon": "youtube", "tag": "international", "medianMs": 142, "minMs": 132, "maxMs": 158, "success": 12, "total": 12, "dots": []int{142, 138, 146, 140, 149, 135, 144, 132, 150, 139, 143, 158}},
		},
		"splits": []any{
			map[string]any{"name": "百度", "enName": "Baidu", "icon": "baidu", "group": "domestic", "ip": "39.180.138.19", "countryCode": "cn", "geoZh": "中国 浙江 杭州 移动", "geoEn": "China Zhejiang Hangzhou", "latencyMs": 24, "status": "ok"},
			map[string]any{"name": "淘宝", "enName": "Taobao", "icon": "taobao", "group": "domestic", "ip": "39.180.138.19", "countryCode": "cn", "geoZh": "中国 浙江 杭州 移动", "geoEn": "China Zhejiang Hangzhou", "latencyMs": 31, "status": "ok"},
			map[string]any{"name": "Google", "enName": "Google", "icon": "google", "group": "international", "ip": "54.65.230.180", "countryCode": "jp", "geoZh": "日本 东京 AWS", "geoEn": "Japan Tokyo AWS", "latencyMs": 58, "status": "ok"},
			map[string]any{"name": "GitHub", "enName": "GitHub", "icon": "github", "group": "international", "ip": "54.65.230.180", "countryCode": "jp", "geoZh": "日本 东京 AWS", "geoEn": "Japan Tokyo AWS", "latencyMs": 62, "status": "ok"},
			map[string]any{"name": "ChatGPT", "enName": "ChatGPT", "icon": "openai", "group": "ai", "ip": "54.65.230.180", "countryCode": "jp", "geoZh": "日本 东京 AWS", "geoEn": "Japan Tokyo AWS", "latencyMs": 71, "status": "ok"},
			map[string]any{"name": "Claude", "enName": "Claude", "icon": "claude", "group": "ai", "ip": "54.65.230.180", "countryCode": "jp", "geoZh": "日本 东京 AWS", "geoEn": "Japan Tokyo AWS", "latencyMs": 74, "status": "ok"},
		},
	}
}

func (a *app) netProbeInput(cfg engine.NetProbeConfig, force bool, now time.Time) (map[string]any, int64, bool) {
	if a.netProbeFn != nil {
		data := a.netProbeFn(context.Background(), cfg, force)
		if data == nil {
			return sampleNetProbeData(now), now.UnixMilli(), true
		}
		at := now.UnixMilli()
		if v, ok := data["fetchedAt"].(int64); ok && v > 0 {
			at = v
		} else if f, ok := data["fetchedAt"].(float64); ok && f > 0 {
			at = int64(f)
		}
		stale, _ := data["stale"].(bool)
		return data, at, stale
	}

	set := a.store.Settings()
	key := netProbeKey(cfg)

	a.netProbe.mu.Lock()
	cached, hasCached := a.netProbe.entries[key]
	a.netProbe.mu.Unlock()

	if !hasCached {
		if diskData, diskAt, ok := a.readDiskNetProbe(key); ok {
			cached = netProbeEntry{at: diskAt, data: diskData}
			hasCached = true
			a.netProbe.mu.Lock()
			if a.netProbe.entries == nil {
				a.netProbe.entries = map[string]netProbeEntry{}
			}
			a.netProbe.entries[key] = cached
			a.netProbe.mu.Unlock()
		}
	}

	if set.Offline {
		if hasCached && cached.err == "" && len(cached.data) > 0 {
			return cached.data, cached.at.UnixMilli(), true
		}
		return sampleNetProbeData(now), now.UnixMilli(), true
	}

	if !force && hasCached {
		ttl := netProbeTTL
		if cached.err != "" {
			ttl = netProbeErrorTTL
		}
		if now.Sub(cached.at) < ttl {
			if cached.err != "" {
				return sampleNetProbeData(now), now.UnixMilli(), true
			}
			return cached.data, cached.at.UnixMilli(), false
		}
	}

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	rep := netprobe.Run(ctx, netprobe.Config{
		Rounds:       cfg.Rounds,
		IncludeRisk:  cfg.WantRisk(),
		IncludeSplit: cfg.WantSplit(),
	}, netprobe.Options{
		Client: a.probeClient(),
		Now:    func() time.Time { return now },
	})

	if rep.Error != "" {
		if hasCached && cached.err == "" && len(cached.data) > 0 {
			return cached.data, cached.at.UnixMilli(), true
		}
		return sampleNetProbeData(now), now.UnixMilli(), true
	}

	var data map[string]any
	if b, err := json.Marshal(rep); err == nil {
		_ = json.Unmarshal(b, &data)
	}
	if data == nil {
		return sampleNetProbeData(now), now.UnixMilli(), true
	}

	a.netProbe.mu.Lock()
	if a.netProbe.entries == nil {
		a.netProbe.entries = map[string]netProbeEntry{}
	}
	a.netProbe.entries[key] = netProbeEntry{at: now, data: data}
	a.netProbe.mu.Unlock()
	a.writeDiskNetProbe(key, data, now)

	return data, rep.FetchedAt, false
}

func (a *app) forgetNetProbe() {
	a.netProbe.mu.Lock()
	a.netProbe.entries = nil
	a.netProbe.mu.Unlock()
}
