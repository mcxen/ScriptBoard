package main

import (
	"fmt"
	"strings"
	"sync"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/mcpsvc"
	"scriptboard/src/internal/store"
)

// AI Agent brand icons sourced from LobeHub Icons (MIT, github.com/lobehub/lobe-icons).
type aiAgentBrand struct {
	id        string
	label     string
	role      string
	lightHex  string
	darkHex   string
	pathD     string
	innerSVG  string
	fillRule  string
	clipRule  string
}

var aiAgentBrands = []aiAgentBrand{
	{
		id: "claude", label: "Claude Code", role: "MCP CLI",
		lightHex: "#D97757", darkHex: "#E88B6B",
		fillRule: "evenodd",
		pathD:    "M4.709 15.955l4.72-2.647.08-.23-.08-.128H9.2l-.79-.048-2.698-.073-2.339-.097-2.266-.122-.571-.121L0 11.784l.055-.352.48-.321.686.06 1.52.103 2.278.158 1.652.097 2.449.255h.389l.055-.157-.134-.098-.103-.097-2.358-1.596-2.552-1.688-1.336-.972-.724-.491-.364-.462-.158-1.008.656-.722.881.06.225.061.893.686 1.908 1.476 2.491 1.833.365.304.145-.103.019-.073-.164-.274-1.355-2.446-1.446-2.49-.644-1.032-.17-.619a2.97 2.97 0 01-.104-.729L6.283.134 6.696 0l.996.134.42.364.62 1.414 1.002 2.229 1.555 3.03.456.898.243.832.091.255h.158V9.01l.128-1.706.237-2.095.23-2.695.08-.76.376-.91.747-.492.584.28.48.685-.067.444-.286 1.851-.559 2.903-.364 1.942h.212l.243-.242.985-1.306 1.652-2.064.73-.82.85-.904.547-.431h1.033l.76 1.129-.34 1.166-1.064 1.347-.881 1.142-1.264 1.7-.79 1.36.073.11.188-.02 2.856-.606 1.543-.28 1.841-.315.833.388.091.395-.328.807-1.969.486-2.309.462-3.439.813-.042.03.049.061 1.549.146.662.036h1.622l3.02.225.79.522.474.638-.079.485-1.215.62-1.64-.389-3.829-.91-1.312-.329h-.182v.11l1.093 1.068 2.006 1.81 2.509 2.33.127.578-.322.455-.34-.049-2.205-1.657-.851-.747-1.926-1.62h-.128v.17l.444.649 2.345 3.521.122 1.08-.17.353-.608.213-.668-.122-1.374-1.925-1.415-2.167-1.143-1.943-.14.08-.674 7.254-.316.37-.729.28-.607-.461-.322-.747.322-1.476.389-1.924.315-1.53.286-1.9.17-.632-.012-.042-.14.018-1.434 1.967-2.18 2.945-1.726 1.845-.414.164-.717-.37.067-.662.401-.589 2.388-3.036 1.44-1.882.93-1.086-.006-.158h-.055L4.132 18.56l-1.13.146-.487-.456.061-.746.231-.243 1.908-1.312-.006.006z",
	},
	{
		id: "cursor", label: "Cursor", role: "AI IDE",
		lightHex: "#181715", darkHex: "#EAE8E3",
		fillRule: "evenodd",
		pathD:    "M22.106 5.68L12.5.135a.998.998 0 00-.998 0L1.893 5.68a.84.84 0 00-.419.726v11.186c0 .3.16.577.42.727l9.607 5.547a.999.999 0 00.998 0l9.608-5.547a.84.84 0 00.42-.727V6.407a.84.84 0 00-.42-.726zm-.603 1.176L12.228 22.92c-.063.108-.228.064-.228-.061V12.34a.59.59 0 00-.295-.51l-9.11-5.26c-.107-.062-.063-.228.062-.228h18.55c.264 0 .428.286.296.514z",
	},
	{
		id: "openai", label: "Codex", role: "Agent CLI",
		lightHex: "#108A6B", darkHex: "#36C29D",
		fillRule: "evenodd",
		pathD:    "M9.205 8.658v-2.26c0-.19.072-.333.238-.428l4.543-2.616c.619-.357 1.356-.523 2.117-.523 2.854 0 4.662 2.212 4.662 4.566 0 .167 0 .357-.024.547l-4.71-2.759a.797.797 0 00-.856 0l-5.97 3.473zm10.609 8.8V12.06c0-.333-.143-.57-.429-.737l-5.97-3.473 1.95-1.118a.433.433 0 01.476 0l4.543 2.617c1.309.76 2.189 2.378 2.189 3.948 0 1.808-1.07 3.473-2.76 4.163zM7.802 12.703l-1.95-1.142c-.167-.095-.239-.238-.239-.428V5.899c0-2.545 1.95-4.472 4.591-4.472 1 0 1.927.333 2.712.928L8.23 5.067c-.285.166-.428.404-.428.737v6.898zM12 15.128l-2.795-1.57v-3.33L12 8.658l2.795 1.57v3.33L12 15.128zm1.796 7.23c-1 0-1.927-.332-2.712-.927l4.686-2.712c.285-.166.428-.404.428-.737v-6.898l1.974 1.142c.167.095.238.238.238.428v5.233c0 2.545-1.974 4.472-4.614 4.472zm-5.637-5.303l-4.544-2.617c-1.308-.761-2.188-2.378-2.188-3.948A4.482 4.482 0 014.21 6.327v5.423c0 .333.143.571.428.738l5.947 3.449-1.95 1.118a.432.432 0 01-.476 0zm-.262 3.9c-2.688 0-4.662-2.021-4.662-4.519 0-.19.024-.38.047-.57l4.686 2.71c.286.167.571.167.856 0l5.97-3.448v2.26c0 .19-.07.333-.237.428l-4.543 2.616c-.619.357-1.356.523-2.117.523zm5.899 2.83a5.947 5.947 0 005.827-4.756C22.287 18.339 24 15.84 24 13.296c0-1.665-.713-3.282-1.998-4.448.119-.5.19-.999.19-1.498 0-3.401-2.759-5.947-5.946-5.947-.642 0-1.26.095-1.88.31A5.962 5.962 0 0010.205 0a5.947 5.947 0 00-5.827 4.757C1.713 5.447 0 7.945 0 10.49c0 1.666.713 3.283 1.998 4.448-.119.5-.19 1-.19 1.499 0 3.401 2.759 5.946 5.946 5.946.642 0 1.26-.095 1.88-.309a5.96 5.96 0 004.162 1.713z",
	},
	{
		id: "gemini", label: "Gemini", role: "CLI / Agent",
		lightHex: "#2F6FE4", darkHex: "#62A5FF",
		fillRule: "evenodd",
		pathD:    "M20.616 10.835a14.147 14.147 0 01-4.45-3.001 14.111 14.111 0 01-3.678-6.452.503.503 0 00-.975 0 14.134 14.134 0 01-3.679 6.452 14.155 14.155 0 01-4.45 3.001c-.65.28-1.318.505-2.002.678a.502.502 0 000 .975c.684.172 1.35.397 2.002.677a14.147 14.147 0 014.45 3.001 14.112 14.112 0 013.679 6.453.502.502 0 00.975 0c.172-.685.397-1.351.677-2.003a14.145 14.145 0 013.001-4.45 14.113 14.113 0 016.453-3.678.503.503 0 000-.975 13.245 13.245 0 01-2.003-.678z",
	},
	{
		id: "antigravity", label: "Antigravity", role: "IDE / Agent",
		lightHex: "#23537A", darkHex: "#5C9CE6",
		fillRule: "evenodd",
		pathD:    "M21.751 22.607c1.34 1.005 3.35.335 1.508-1.508C17.73 15.74 18.904 1 12.037 1 5.17 1 6.342 15.74.815 21.1c-2.01 2.009.167 2.511 1.507 1.506 5.192-3.517 4.857-9.714 9.715-9.714 4.857 0 4.522 6.197 9.714 9.715z",
	},
	{
		id: "windsurf", label: "Windsurf", role: "AI IDE",
		lightHex: "#0B8F7F", darkHex: "#30C7B5",
		clipRule: "evenodd",
		pathD:    "M23.78 5.004h-.228a2.187 2.187 0 00-2.18 2.196v4.912c0 .98-.804 1.775-1.76 1.775a1.818 1.818 0 01-1.472-.773L13.168 5.95a2.197 2.197 0 00-1.81-.95c-1.134 0-2.154.972-2.154 2.173v4.94c0 .98-.797 1.775-1.76 1.775-.57 0-1.136-.289-1.472-.773L.408 5.098C.282 4.918 0 5.007 0 5.228v4.284c0 .216.066.426.188.604l5.475 7.889c.324.466.8.812 1.351.938 1.377.316 2.645-.754 2.645-2.117V11.89c0-.98.787-1.775 1.76-1.775h.002c.586 0 1.135.288 1.472.773l4.972 7.163a2.15 2.15 0 001.81.95c1.158 0 2.151-.973 2.151-2.173v-4.939c0-.98.787-1.775 1.76-1.775h.194c.122 0 .22-.1.22-.222V5.225a.221.221 0 00-.22-.222z",
	},
	{
		id: "githubcopilot", label: "Copilot", role: "VS Code",
		lightHex: "#5B4685", darkHex: "#A48CD4",
		fillRule: "evenodd",
		pathD:    "M19.245 5.364c1.322 1.36 1.877 3.216 2.11 5.817.622 0 1.2.135 1.592.654l.73.964c.21.278.323.61.323.955v2.62c0 .339-.173.669-.453.868C20.239 19.602 16.157 21.5 12 21.5c-4.6 0-9.205-2.583-11.547-4.258-.28-.2-.452-.53-.453-.868v-2.62c0-.345.113-.679.321-.956l.73-.963c.392-.517.974-.654 1.593-.654l.029-.297c.25-2.446.81-4.213 2.082-5.52 2.461-2.54 5.71-2.851 7.146-2.864h.198c1.436.013 4.685.323 7.146 2.864zm-7.244 4.328c-.284 0-.613.016-.962.05-.123.447-.305.85-.57 1.108-1.05 1.023-2.316 1.18-2.994 1.18-.638 0-1.306-.13-1.851-.464-.516.165-1.012.403-1.044.996a65.882 65.882 0 00-.063 2.884l-.002.48c-.002.563-.005 1.126-.013 1.69.002.326.204.63.51.765 2.482 1.102 4.83 1.657 6.99 1.657 2.156 0 4.504-.555 6.985-1.657a.854.854 0 00.51-.766c.03-1.682.006-3.372-.076-5.053-.031-.596-.528-.83-1.046-.996-.546.333-1.212.464-1.85.464-.677 0-1.942-.157-2.993-1.18-.266-.258-.447-.661-.57-1.108-.32-.032-.64-.049-.96-.05zm-2.525 4.013c.539 0 .976.426.976.95v1.753c0 .525-.437.95-.976.95a.964.964 0 01-.976-.95v-1.752c0-.525.437-.951.976-.951zm5 0c.539 0 .976.426.976.95v1.753c0 .525-.437.95-.976.95a.964.964 0 01-.976-.95v-1.752c0-.525.437-.951.976-.951zM7.635 5.087c-1.05.102-1.935.438-2.385.906-.975 1.037-.765 3.668-.21 4.224.405.394 1.17.657 1.995.657h.09c.649-.013 1.785-.176 2.73-1.11.435-.41.705-1.433.675-2.47-.03-.834-.27-1.52-.63-1.813-.39-.336-1.275-.482-2.265-.394zm6.465.394c-.36.292-.6.98-.63 1.813-.03 1.037.24 2.06.675 2.47.968.957 2.136 1.104 2.776 1.11h.044c.825 0 1.59-.263 1.995-.657.555-.556.765-3.187-.21-4.224-.45-.468-1.335-.804-2.385-.906-.99-.088-1.875.058-2.265.394zM12 7.615c-.24 0-.525.015-.84.044.03.16.045.336.06.526l-.001.159a2.94 2.94 0 01-.014.25c.225-.022.425-.027.612-.028h.366c.187 0 .387.006.612.028-.015-.146-.015-.277-.015-.409.015-.19.03-.365.06-.526a9.29 9.29 0 00-.84-.044z",
	},
	{
		id: "workbuddy", label: "WorkBuddy", role: "Tencent",
		lightHex: "#05A678", darkHex: "#20D39C",
		fillRule: "evenodd",
		innerSVG: `<path d="M18.777 1.647c.28-.02.536.114.972.51 1.018.926 2.437 2.828 3.318 4.452l.34.631.482.24.11.06v3.638a5.206 5.206 0 00-5.32-1.23c-.491.166-1.021.471-2.08 1.082l-6.09 3.516c-1.057.61-1.586.916-1.975 1.259a5.208 5.208 0 00-1.493 5.572c.165.49.471 1.02 1.082 2.08l.315.543h-3.26c-.685 0-1.34-.135-1.939-.377-.169-.956-.009-1.789.469-2.335.158-.18.164-.189.13-.493a11.846 11.846 0 01-.057-1.711l.02-.444-.667-1.18C2.1 15.622 1.445 14.078 1.192 12.9c-.133-.647-.125-.934.04-1.146.1-.128.427-.261.822-.334.994-.175 3.162-.017 5.575.41l.25.043.551-.487c.915-.81 1.522-1.264 2.641-1.962 1.167-.73 2.484-1.331 3.967-1.807l.476-.152.261-.688c.937-2.471 1.896-4.293 2.58-4.9.235-.21.25-.22.422-.23z"/><path d="M12.139 18.2a1.203 1.203 0 011.642.44l1.296 2.243a1.204 1.204 0 01-2.083 1.203l-1.296-2.243a1.203 1.203 0 01.44-1.644zM18.629 14.452a1.203 1.203 0 011.642.44l1.295 2.244a1.203 1.203 0 11-2.083 1.203l-1.295-2.243a1.203 1.203 0 01.44-1.644z"/>`,
	},
	{
		id: "qwen", label: "千问办公", role: "Qwen",
		lightHex: "#2B46E8", darkHex: "#6C84FF",
		fillRule: "evenodd",
		pathD:    "M19.713 2.825h-5.907c0-.251-.066-.503-.196-.728L12.819.728A1.46 1.46 0 0 0 11.559 0h-1.58c-.52 0-1 .275-1.26.728l-2.42 4.19a1.45 1.45 0 0 0 0 1.453l.791 1.37c.26.448.74.727 1.26.727h11.36c.52 0 1-.275 1.26-.728l.79-1.37a1.45 1.45 0 0 0 0-1.451l-.79-1.37a1.46 1.46 0 0 0-1.26-.728zM.195 9.905l2.951 5.115a1.46 1.46 0 0 0-.531.531l-.791 1.37a1.45 1.45 0 0 0 0 1.452l.79 1.37c.26.448.74.727 1.26.727h4.84c.52 0 1-.275 1.26-.728l.79-1.37a1.45 1.45 0 0 0 0-1.451L5.086 7.083a1.46 1.46 0 0 0-1.26-.728h-1.58c-.52 0-1 .276-1.26.728l-.79 1.37a1.45 1.45 0 0 0 0 1.452m15.888 13.367 2.951-5.115c.217.125.469.196.728.196h1.582c.52 0 1-.275 1.26-.728l.79-1.37a1.45 1.45 0 0 0 0-1.451l-2.42-4.191a1.46 1.46 0 0 0-1.259-.728h-1.582c-.52 0-1 .276-1.259.728l-5.678 9.838a1.45 1.45 0 0 0 0 1.452l.79 1.37c.26.448.74.727 1.26.727h1.582c.52 0 1-.275 1.26-.728z",
	},
	{
		id: "doubao", label: "豆包工作", role: "ByteDance",
		lightHex: "#3655F5", darkHex: "#7A8EFF",
		fillRule: "evenodd",
		innerSVG: `<path d="M5.31 15.756c.172-3.75 1.883-5.999 2.549-6.739-3.26 2.058-5.425 5.658-6.358 8.308v1.12C1.501 21.513 4.226 24 7.59 24a6.59 6.59 0 002.2-.375c.353-.12.7-.248 1.039-.378.913-.899 1.65-1.91 2.243-2.992-4.877 2.431-7.974.072-7.763-4.5l.002.001z" fill-opacity=".5"/><path d="M22.57 10.283c-1.212-.901-4.109-2.404-7.397-2.8.295 3.792.093 8.766-2.1 12.773a12.782 12.782 0 01-2.244 2.992c3.764-1.448 6.746-3.457 8.596-5.219 2.82-2.683 3.353-5.178 3.361-6.66a2.737 2.737 0 00-.216-1.084v-.002zM14.303 1.867C12.955.7 11.248 0 9.39 0 7.532 0 5.883.677 4.545 1.807 2.791 3.29 1.627 5.557 1.5 8.125v9.201c.932-2.65 3.097-6.25 6.357-8.307.5-.318 1.025-.595 1.569-.829 1.883-.801 3.878-.932 5.746-.706-.222-2.83-.718-5.002-.87-5.617h.001z"/><path d="M17.305 4.961a199.47 199.47 0 01-1.08-1.094c-.202-.213-.398-.419-.586-.622l-1.333-1.378c.151.615.648 2.786.869 5.617 3.288.395 6.185 1.898 7.396 2.8-1.306-1.275-3.475-3.487-5.266-5.323z" fill-opacity=".5"/>`,
	},
}

var (
	aiBrandSVGOnce sync.Once
	aiBrandSVGs    map[string]*ui.SVG
)

func aiBrandSVG(id string) *ui.SVG {
	aiBrandSVGOnce.Do(func() {
		aiBrandSVGs = make(map[string]*ui.SVG, len(aiAgentBrands))
		for _, b := range aiAgentBrands {
			attrs := ""
			if b.fillRule != "" {
				attrs += fmt.Sprintf(` fill-rule="%s"`, b.fillRule)
			}
			if b.clipRule != "" {
				attrs += fmt.Sprintf(` clip-rule="%s"`, b.clipRule)
			}
			inner := b.innerSVG
			if inner == "" {
				inner = fmt.Sprintf(`<path d="%s"/>`, b.pathD)
			}
			raw := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"%s>%s</svg>`, attrs, inner)
			aiBrandSVGs[b.id] = ui.MustParseSVG([]byte(raw))
		}
	})
	return aiBrandSVGs[id]
}

func (a *app) openAgentGuideModal() {
	a.agentGuideOpen = true
	a.bump()
}

func (a *app) ensureMCPEnabledForGuide() store.MCPSettings {
	m := a.store.Settings().MCP
	changed := false
	if !m.Enabled {
		m.Enabled = true
		changed = true
	}
	if m.Key == "" {
		m.Key = mcpsvc.NewKey()
		changed = true
	}
	if m.ReadOnly {
		m.ReadOnly = false
		changed = true
	}
	if changed {
		a.saveMCP(m)
	}
	return m
}

func agentGuideScenarioLabels() []string {
	return []string{
		tr("先问需求再定制"),
		tr("菜单栏悬浮面板"),
		tr("桌面 Bento 看板"),
		tr("宽屏分栏详情"),
	}
}

func (a *app) agentGuidePromptText(m store.MCPSettings) string {
	var goal string
	switch a.agentGuideScenario {
	case 1:
		goal = tr("帮我创建一个 ScriptBoard 菜单栏悬浮面板组件（SBA / .bar）。")
	case 2:
		goal = tr("帮我创建一个 ScriptBoard 桌面 Bento 看板组件（支持首页与桌面小组件）。")
	case 3:
		goal = tr("帮我创建一个 ScriptBoard 宽屏分栏详情组件（detail-layout=\"split\" 交互主从视图）。")
	default:
		goal = tr("帮我创建一个符合我个人工作流的 ScriptBoard 新组件。")
	}

	var b strings.Builder
	b.WriteString(goal)
	b.WriteString("\n\n")
	b.WriteString(tr("请先调用 MCP 工具 `bar_design_brief`（或读取 MCP prompt `clarify_widget_design`）了解规范，再用简短清晰的 2–4 个选择题向我确认："))
	b.WriteString("\n")
	b.WriteString(tr("1. 核心用途与数据源（公开 API、Cookie 会话、本地命令或静态展示）；\n2. 目标展示位置（菜单栏 panel、首页卡片、桌面组件、还是宽屏详情）；\n3. 期望界面模式（极简单值、Bento 多格、分栏详情 split，以及 glass / paper 材质）。"))
	b.WriteString("\n\n")
	b.WriteString(tr("确认我的意图后，先用 `bar_templates` / `bar_guide` 参考设计规范，完成编码并用 `bar_check`、`bar_run`、`bar_preview`（检查明暗双主题与视觉审核）验证通过，再调用 `bar_save` 或 `sba_install` 直接装进我的 ScriptBoard。"))
	if m.Enabled && m.Key != "" {
		b.WriteString("\n\n---\n")
		b.WriteString(fmt.Sprintf(tr("ScriptBoard MCP 地址：%s\nAuthorization: Bearer %s"), connectURL(m), m.Key))
	}
	return b.String()
}

func (a *app) agentGuideDialog(compact bool) {
	if !a.agentGuideOpen {
		return
	}
	p := pal()
	m := a.store.Settings().MCP
	closeDialog := func() {
		a.agentGuideOpen = false
		a.bump()
	}
	copyPromptAndNotify := func(ensureMCP bool) {
		cfg := m
		if ensureMCP {
			cfg = a.ensureMCPEnabledForGuide()
		}
		copyText(a.agentGuidePromptText(cfg))
		if ensureMCP && !m.Enabled {
			a.pushToast(tr("已开启 MCP 服务并复制提示词，快去粘贴给 AI Agent 吧"), "", "success", "", nil)
		} else {
			a.pushToast(tr("已复制提示词，粘贴到任意 AI Agent 即可开始"), "", "success", "", nil)
		}
	}

	paperModal(&a.agentGuideOpen, closeDialog, 560, 0, tr("想要更多组件吗？"), compact, func(_ ui.Element) {
		ui.ScrollView().Style(s.Width(s.Fill), s.Padding(20), s.Gap(14), s.Shrink(1)).Children(func() {
			// Header
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(10)).Children(func() {
				ui.Row().Style(s.Align(s.Center), s.Gap(10), s.Grow(1), s.MinWidth(0)).Children(func() {
					ui.Box().Style(
						s.Width(32), s.Height(32), s.Radius(radControl),
						s.Background(p.accentSoft), s.BorderWidth(1), s.BorderColor(p.accent.Alpha(0.28)),
						s.Align(s.Center), s.Justify(s.Center), s.NoShrink(true),
					).Children(func() {
						ui.Icon(icon("help-circle")).Style(s.FontSize(16), s.TextColor(p.accent))
					})
					ui.Column().Style(s.Gap(2), s.Grow(1), s.MinWidth(0)).Children(func() {
						ui.Text(tr("想要更多组件吗？")).Style(s.FontSize(fsHeading), s.FontWeight(650), s.TextColor(p.text))
						ui.Text(tr("复制提示词给你的 AI Agent，通过 MCP 对话几步即可为你生成并安装组件。")).Style(s.FontSize(fsCaption), s.TextColor(p.muted))
					})
				})
				toolbarIconBtn("agent-guide-close", "x", tr("关闭"), false, false).OnClick(closeDialog)
			})

			// Open-source AI Agent icons grid (from LobeHub MIT icon set)
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Text(tr("支持任意兼容 MCP 的开源与主流 AI Agent")).Style(s.FontSize(fsCaption), s.FontWeight(600), s.TextColor(p.muted))
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(8)).Children(func() {
					for _, ag := range aiAgentBrands {
						brandCol := s.Hex(ag.lightHex)
						if p.dark {
							brandCol = s.Hex(ag.darkHex)
						}
						if isMac() {
							brandCol = macBlack
						}
						ui.Row().Key("agent-brand-"+ag.id).Style(
							s.Padding(6, 10), s.Radius(radControl), s.Gap(7),
							s.Background(p.sidebar), s.BorderWidth(1), s.BorderColor(p.hairline),
							s.Align(s.Center),
						).Children(func() {
							ui.Icon(aiBrandSVG(ag.id)).Style(s.FontSize(14), s.TextColor(brandCol), s.NoShrink(true))
							ui.Text(tr(ag.label)).Style(s.FontSize(fsCaption), s.FontWeight(600), s.TextColor(p.text), s.NoWrap(true))
							ui.Text(ag.role).Style(s.FontSize(fsTiny), s.TextColor(p.faint), s.NoWrap(true))
						})
					}
				})
			})

			// Scenario selector + Prompt preview
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Justify(s.SpaceBetween), s.Gap(8), s.Wrap(true)).Children(func() {
					ui.Text(tr("选择提示词方向")).Style(s.FontSize(fsCaption), s.FontWeight(600), s.TextColor(p.muted))
					if m.Enabled {
						chip(tr("MCP 已就绪 · 端口 ")+fmt.Sprintf("%d", m.PortOrDefault()), p.down, p.down.Alpha(0.14))
					} else {
						chip(tr("MCP 未开启 · 复制时可一键启用"), p.warn, p.warn.Alpha(0.14))
					}
				})
				paperSegmented(&a.agentGuideScenario, a.bump, agentGuideScenarioLabels()...)
				promptPreview := a.agentGuidePromptText(m)
				ui.Column().Style(
					s.Width(s.Fill), s.Padding(12, 14), s.Radius(radControl),
					s.Background(p.sidebar), s.BorderWidth(1), s.BorderColor(p.hairline), s.Gap(6),
				).Children(func() {
					ui.Text(promptPreview).Style(s.FontSize(fsCaption), s.TextColor(p.text))
				})
			})

			// Primary CTA + MCP Config Quick Copy
			ui.Column().Style(s.Width(s.Fill), s.Gap(8)).Children(func() {
				ui.Row().Style(s.Width(s.Fill), s.Gap(8), s.Wrap(true)).Children(func() {
					if m.Enabled {
						primaryBtn(tr("复制组件生成提示词")).Key("agent-guide-copy-prompt").Style(s.Grow(1)).OnClick(func() {
							copyPromptAndNotify(false)
						})
					} else {
						primaryBtn(tr("开启 MCP 并复制提示词")).Key("agent-guide-enable-copy").Style(s.Grow(1)).OnClick(func() {
							copyPromptAndNotify(true)
						})
					}
					btn(tr("复制 MCP JSON")).Key("agent-guide-copy-json").OnClick(func() {
						cfg := a.ensureMCPEnabledForGuide()
						copyText(httpConfig(cfg))
						a.pushToast(tr("已复制 MCP HTTP 配置 JSON"), "", "success", "", nil)
					})
					btn(tr("复制 Claude 命令")).Key("agent-guide-copy-claude").OnClick(func() {
						cfg := a.ensureMCPEnabledForGuide()
						copyText(claudeCodeCommand(cfg))
						a.pushToast(tr("已复制 Claude Code 安装命令"), "", "success", "", nil)
					})
				})
			})
		})
	})
}
