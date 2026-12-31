package main

import "scriptboard/src/internal/bar"

type panelTemplateLabel struct {
	title, style, description string
}

// These labels are for the curated chooser only. Template metadata and source
// keep their original authored text for MCP, exports, and newly opened drafts.
var panelTemplateLabels = map[string]panelTemplateLabel{
	"native-glass":        {"Apple 原生玻璃", "半透明极简", "以大号读数、小时曲线和区间条呈现状态。"},
	"bento-glass":         {"Bento 玻璃面板", "无边框 Bento", "用时段切换、趋势线和四格指标展示读数。"},
	"quota-ring":          {"会话配额环", "无边框环形", "用渐变环和明细展示配额与已用量。"},
	"utility-switchboard": {"实用工具控制台", "无边框控制中心", "把开关、分段标签和快捷操作排在同一面板。"},
	"ops-feed":            {"运维状态列表", "轻量玻璃事件列表", "按严重程度筛选事件，并显示状态和延迟。"},
	"matrix-minimal":      {"极简 LED 点阵", "深色 HUD 与 LED 点阵", "用发光环、进度条和微型曲线显示读数。"},
	"world-clock-map":     {"世界时钟 · 地图详情", "玻璃面板与昼夜地图", "从城市列表进入当地时间与昼夜分布。"},
	"wifi-permit":         {"Wi-Fi 通行证", "护照印章与二维码", "用黑白印章版式展示网络信息与离线二维码。"},
	"usage-trend":         {"AI 开支趋势", "Paper & Ink 交互趋势", "按时段比较各来源开支，点击图例切换曲线。"},
}

func panelTemplateText(tpl bar.Template) panelTemplateLabel {
	if labels, ok := panelTemplateLabels[tpl.ID]; ok {
		return panelTemplateLabel{tr(labels.title), tr(labels.style), tr(labels.description)}
	}
	return panelTemplateLabel{tpl.Name, tpl.Style, tpl.Description}
}
