package main

import (
	"testing"

	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/community"
)

func TestCommunityDuotoneIconsRenderAll25(t *testing.T) {
	resetSkin(t)
	if len(communityIconDefs) != 25 {
		t.Fatalf("expected 25 bespoke community duotone icons, got %d", len(communityIconDefs))
	}
	widgets := []community.Widget{
		{ID: "gold-kv", Name: "黄金实时看板", Kind: "js", Category: "finance", Icon: "coins", File: "widget.js"},
		{ID: "fx-rates", Name: "实时汇率看板", Kind: "js", Category: "finance", Icon: "dollar-sign", File: "widget.js"},
		{ID: "crypto-spot", Name: "加密货币行情", Kind: "js", Category: "finance", Icon: "circle-dollar-sign", File: "widget.js"},
		{ID: "sb-ping-bar", Name: "Ping 网络延迟监控", Kind: "bar", Category: "network", Icon: "activity", File: "widget.bar"},
		{ID: "open-slum", Name: "Open SLUM 监控", Kind: "bar", Category: "network", Icon: "server", File: "widget.bar"},
		{ID: "ip-dashboard", Name: "IP 与网络看板", Kind: "js", Category: "network", Icon: "layout-grid", File: "widget.js"},
		{ID: "edge-health-glass", Name: "节点健康监控", Kind: "bar", Category: "system", Icon: "zap", File: "widget.bar"},
		{ID: "wifi-permit", Name: "Wi-Fi 通行证", Kind: "bar", Category: "system", Icon: "wifi", File: "widget.bar"},
		{ID: "magpie-quotas", Name: "Magpie 额度", Kind: "bar", Category: "dev", Icon: "gauge", File: "widget.bar"},
		{ID: "magpie-quotas-card", Name: "Magpie 额度卡片", Kind: "js", Category: "dev", Icon: "chart-bar-big", File: "widget.js"},
		{ID: "agy-resets", Name: "AgyResets", Kind: "bar", Category: "other", Icon: "rotate-ccw", File: "widget.bar"},
		{ID: "agy-resets-card", Name: "AgyResets · 卡片版", Kind: "js", Category: "other", Icon: "refresh-cw", File: "widget.js"},
		{ID: "v2ex-reader", Name: "V2EX 阅读器", Kind: "bar", Category: "life", Icon: "panel-left", File: "widget.bar"},
		{ID: "coolapk-reader", Name: "酷安阅读器", Kind: "bar", Category: "life", Icon: "sparkles", File: "widget.bar"},
		{ID: "douban-daily-poster", Name: "豆瓣每日海报", Kind: "bar", Category: "life", Icon: "film", File: "widget.bar"},
		{ID: "bing-wallpapers", Name: "必应每日壁纸", Kind: "js", Category: "life", Icon: "image", File: "widget.js"},
		{ID: "anime-trending", Name: "热度榜 Anime Trending", Kind: "bar", Category: "life", Icon: "trending-up", File: "widget.bar"},
		{ID: "anime-airing", Name: "放送日历 Anime Airing", Kind: "bar", Category: "life", Icon: "calendar-days", File: "widget.bar"},
		{ID: "world-clock", Name: "世界时钟", Kind: "js", Category: "life", Icon: "sun", File: "widget.js"},
		{ID: "world-clock-map", Name: "世界时钟 · 地图版", Kind: "bar", Category: "life", Icon: "globe", File: "widget.bar"},
		{ID: "weather-pastel-cards", Name: "晴彩天气", Kind: "bar", Category: "life", Icon: "cloud-sun", File: "widget.bar"},
		{ID: "sb-weather-bar", Name: "天气状态栏", Kind: "bar", Category: "life", Icon: "thermometer", File: "widget.bar"},
		{ID: "aqi-neon", Name: "空气质量霓虹条", Kind: "js", Category: "life", Icon: "wind", File: "widget.js"},
		{ID: "year-countdown", Name: "年度与节日倒计时", Kind: "js", Category: "life", Icon: "bell", File: "widget.js"},
		{ID: "makeup-mirror", Name: "化妆镜 · macOS", Kind: "bar", Category: "life", Icon: "kubai:mirror", File: "widget.bar"},
	}
	for _, w := range widgets {
		svg, fam, ok := communityIconSVG(w.ID)
		if !ok || svg == nil || fam == "" {
			t.Fatalf("missing bespoke duotone icon for %s", w.ID)
		}
	}

	a := newTestApp(t)
	a.comm.loaded = true
	a.comm.items = widgets
	tt := ui.NewTester(a.view, 1180, 820)
	settle(tt)
	click(t, tt, "社区")
	requireText(t, tt, "黄金实时看板")
	writeQAShot(t, tt, "community_duotone_light.png")

	setThemeMode(themeDark)
	a.syncAppearance()
	settle(tt)
	writeQAShot(t, tt, "community_duotone_dark.png")
}
