package mcpsvc

import (
	"encoding/json"
	"fmt"
	"strings"

	"scriptboard/src/internal/store"
)

// PromptArgument describes one input parameter of an MCP prompt template.
type PromptArgument struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
}

// Prompt describes an MCP prompt exposed by prompts/list.
type Prompt struct {
	Name        string           `json:"name"`
	Description string           `json:"description,omitempty"`
	Arguments   []PromptArgument `json:"arguments,omitempty"`
}

// AllPrompts returns the built-in interactive design workflows exposed via MCP prompts/list.
func AllPrompts() []Prompt {
	return []Prompt{
		{
			Name:        "clarify_widget_design",
			Description: "Interview the user with 2-4 concise multiple-choice questions on intent, target window surfaces, and UI layout mode before scaffolding a ScriptBoard component.",
			Arguments: []PromptArgument{
				{Name: "idea", Description: "Short description of what the user wants to track or build", Required: false},
			},
		},
		{
			Name:        "create_widget",
			Description: "End-to-end workflow to design, check, run, preview (light + dark), and install a new ScriptBoard SBA or .bar component.",
			Arguments: []PromptArgument{
				{Name: "idea", Description: "Widget purpose or API/data source", Required: false},
				{Name: "surface", Description: "Preferred surface: menuBar, home, desktop, or detail", Required: false},
				{Name: "uiMode", Description: "Preferred layout: bento, split, minimal, or table", Required: false},
			},
		},
		{
			Name:        "adapt_split_detail",
			Description: "Upgrade an existing ScriptBoard component to expose a dedicated wide-screen split detail view (detail-layout=\"split\") alongside its compact panel/home view.",
			Arguments: []PromptArgument{
				{Name: "id", Description: "Existing component or .bar id", Required: true},
			},
		},
	}
}

func getPrompt(name string, args map[string]string) (map[string]any, *rpcError) {
	idea := strings.TrimSpace(args["idea"])
	surface := strings.TrimSpace(args["surface"])
	uiMode := strings.TrimSpace(args["uiMode"])
	id := strings.TrimSpace(args["id"])

	switch name {
	case "clarify_widget_design":
		var b strings.Builder
		b.WriteString("You are building a custom ScriptBoard component via MCP.\n")
		if idea != "" {
			fmt.Fprintf(&b, "User idea: %s\n\n", idea)
		}
		b.WriteString("Step 1 — Call `bar_design_brief` first with any details you already know.\n")
		b.WriteString("Step 2 — Ask the user 2-4 concise clarifying questions (offer short numbered options, do not dump code yet):\n")
		b.WriteString("  1. Purpose & Data Source: public JSON API (`sources`), authenticated session (`CookieJar`/credentials), local CLI command (`cmd_save`), or interactive local state (`$metrix.storage`)?\n")
		b.WriteString("  2. Target Surfaces: Menu bar floating panel (`menuBar`), Home Bento card (`home`), Floating desktop widget (`desktop`), and/or Dedicated wide detail page (`detail`)?\n")
		b.WriteString("  3. UI Layout & Visual Style: Minimal hero single-metric, Bento multi-tile grid, Split master-detail (`detail-layout=\"split\"`), and Material (`glass` vs `paper` Paper & Ink vs `hud`)?\n")
		b.WriteString("Step 3 — Once the user confirms, inspect `bar_guide` + `bar_templates` (`bar_template_get`), validate with `bar_check` + `bar_run`, visually inspect Light & Dark screenshots with `bar_preview`, and install via `bar_save` or `sba_install`.")
		return map[string]any{
			"description": "Ask concise intent and UI layout questions before building a ScriptBoard component",
			"messages": []map[string]any{
				{"role": "user", "content": map[string]any{"type": "text", "text": b.String()}},
			},
		}, nil

	case "create_widget":
		text := fmt.Sprintf(
			"Build a ScriptBoard component (idea=%q, surface=%q, uiMode=%q).\n"+
				"1. Call `bar_design_brief` to inspect matching templates, existing IDs, and clarifying questions.\n"+
				"2. If `surface`, `uiMode`, or data source is ambiguous, briefly ask the user before coding.\n"+
				"3. Read `bar_guide` (and `bar_detail_schema` if building a `detail` / `split` surface).\n"+
				"4. Test with `bar_check`, `bar_run`, and `bar_preview` (verify zero contrast/overflow issues in Light & Dark).\n"+
				"5. Save via `bar_save` (or `sba_install` / `plugin_save`) and pin placement via `tray_set` if requested.",
			idea, surface, uiMode,
		)
		return map[string]any{
			"description": "Design, test, preview, and install a ScriptBoard component",
			"messages": []map[string]any{
				{"role": "user", "content": map[string]any{"type": "text", "text": text}},
			},
		}, nil

	case "adapt_split_detail":
		if id == "" {
			return nil, &rpcError{-32602, "argument \"id\" is required for adapt_split_detail"}
		}
		text := fmt.Sprintf(
			"Upgrade existing component %q to provide a rich wide-screen split detail experience:\n"+
				"1. Call `bar_get` (id=%q) and `bar_detail_schema` to inspect current UI and declared windows.\n"+
				"2. Add `detail-layout=\"split\"` (master list / category sidebar on left + inspector / chart / actions on right) while preserving compact `panel` rendering.\n"+
				"3. Validate with `bar_detail_validate`, `bar_run`, and `bar_preview`, then update with `bar_save`.",
			id, id,
		)
		return map[string]any{
			"description": "Add a wide split detail layout to an existing ScriptBoard component",
			"messages": []map[string]any{
				{"role": "user", "content": map[string]any{"type": "text", "text": text}},
			},
		}, nil

	default:
		return nil, &rpcError{-32602, fmt.Sprintf("unknown prompt %q", name)}
	}
}

func designBriefTool() Tool {
	return Tool{
		Name: "bar_design_brief",
		Description: "Call this FIRST before creating a new ScriptBoard component. Returns structured clarifying questions " +
			"(goal/data source, target window surfaces, UI layout/material modes), best matching built-in templates, " +
			"recommended packaging (.bar vs SBA v1 vs JS plugin), and currently used IDs to avoid collisions.",
		InputSchema: obj(map[string]any{
			"idea":        str("optional short user goal or component description"),
			"surface":     str("optional known target surface: menuBar, home, desktop, detail, multi"),
			"uiMode":      str("optional known layout mode: minimal, bento, split, table, feed, switchboard"),
			"visualStyle": str("optional known material/style: glass, paper, hud"),
			"dataSource":  str("optional known source type: public_api, cookie_auth, local_cmd, static"),
		}),
	}
}

func (s Server) designBrief(a map[string]any) (string, error) {
	str := func(k string) string {
		v, _ := a[k].(string)
		return strings.TrimSpace(v)
	}
	idea := str("idea")
	surface := str("surface")
	uiMode := str("uiMode")
	visualStyle := str("visualStyle")
	dataSource := str("dataSource")

	var existingIDs []string
	if st, err := store.Open(s.DataDir); err == nil {
		for _, sc := range st.Scripts() {
			existingIDs = append(existingIDs, sc.ID)
		}
	}

	var questions []map[string]any
	if dataSource == "" {
		questions = append(questions, map[string]any{
			"key":      "dataSource",
			"question": "组件数据从哪里来？",
			"options": []string{
				"public_api: 公开 HTTP/REST/RSS 接口",
				"cookie_auth: 需要登录 Cookie / Token 的站点或内部系统",
				"local_cmd: 本机 CLI 命令 / 系统状态检测",
				"static: 纯本地交互工具 / 计时器 / 备忘看板",
			},
		})
	}
	if surface == "" {
		questions = append(questions, map[string]any{
			"key":      "surface",
			"question": "组件主要展示在哪些位置？（可多选）",
			"options": []string{
				"menuBar: 菜单栏图标 + 点击悬浮面板",
				"home: 首页 Bento 卡片概览",
				"desktop: 桌面独立悬浮小组件",
				"detail: 主窗口宽屏详情视图",
			},
		})
	}
	if uiMode == "" {
		questions = append(questions, map[string]any{
			"key":      "uiMode",
			"question": "偏好的界面交互形态与材质风格？",
			"options": []string{
				"minimal + glass: 极简超大指标 + 苹果原生毛玻璃层级（适合菜单栏与单一重点数据）",
				"bento + paper: Bento 多格卡片布局 + 纸墨编排（适合多指标监控）",
				"split + detail: 左栏列表/筛选 + 右栏详情/图表（适合信息流、清单、仓库/设备管理）",
				"switchboard + glass: 开关/滑块/快捷控制面板（适合本地脚本、网络与快捷开关）",
			},
		})
	}

	lowerIdea := strings.ToLower(idea + " " + uiMode + " " + surface + " " + dataSource)
	var templates []string
	switch {
	case strings.Contains(lowerIdea, "split") || strings.Contains(lowerIdea, "feed") || strings.Contains(lowerIdea, "ops") || strings.Contains(lowerIdea, "news"):
		templates = []string{"ops-feed", "native-glass"}
	case strings.Contains(lowerIdea, "quota") || strings.Contains(lowerIdea, "usage") || strings.Contains(lowerIdea, "progress") || strings.Contains(lowerIdea, "ring"):
		templates = []string{"quota-ring", "bento-glass"}
	case strings.Contains(lowerIdea, "switch") || strings.Contains(lowerIdea, "control") || strings.Contains(lowerIdea, "toggle") || strings.Contains(lowerIdea, "cmd"):
		templates = []string{"utility-switchboard", "sb-rhythm"}
	case strings.Contains(lowerIdea, "clock") || strings.Contains(lowerIdea, "map") || strings.Contains(lowerIdea, "geo"):
		templates = []string{"world-clock-map", "bento-glass"}
	default:
		templates = []string{"native-glass", "bento-glass", "quota-ring"}
	}

	packaging := "bar (.bar XML bundle with live VDOM panel, CookieJar, persistent storage, and optional split detail)"
	if uiMode == "split" || strings.Contains(lowerIdea, "sba") || strings.Contains(lowerIdea, "multi") {
		packaging = "SBA v1 archive (sba_install) or .bar with detail-layout=\"split\" for multi-window menus + detail screens"
	}

	payload := map[string]any{
		"knownContext": map[string]any{
			"idea":        idea,
			"surface":     surface,
			"uiMode":      uiMode,
			"visualStyle": visualStyle,
			"dataSource":  dataSource,
		},
		"clarifyingQuestionsNeeded": len(questions) > 0,
		"questionsForUser":          questions,
		"recommendedTemplates":      templates,
		"recommendedFormat":         packaging,
		"existingComponentIDs":      existingIDs,
		"designRules": []string{
			"Ask the user unanswered clarifying questions concisely BEFORE generating final code unless the user already gave full requirements.",
			"Use `bar_template_get` on one of recommendedTemplates for layout & spacing fidelity.",
			"Use `$ui.topBar`, `$ui.hero`, `$ui.divider()`, and `material=\"glass\"` instead of nested cards-within-cards.",
			"Always run `bar_check`, `bar_run`, and `bar_preview` (inspect lightPath & darkPath) before saving via `bar_save` or `sba_install`.",
		},
	}
	b, _ := json.MarshalIndent(payload, "", "  ")
	return string(b), nil
}
