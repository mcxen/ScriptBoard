package engine

import (
	"fmt"
	"strings"
)

// CardActionProblems validates declarative card buttons the same way menu entries
// are validated so script_check / script_run catch typos early.
func CardActionProblems(actions []CardAction) []string {
	var out []string
	for _, a := range actions {
		if a.Label == "" {
			out = append(out, "卡片按钮缺少 label")
			continue
		}
		raw := strings.TrimSpace(a.Action)
		switch {
		case raw == "refresh", raw == "toggle_desktop", raw == "page:prev", raw == "page:next", raw == "save_image", raw == "share_image",
			raw == "detail", strings.HasPrefix(raw, "detail:") && len(raw) > len("detail:"),
			raw == "set_vars" && len(a.Params) > 0, strings.HasPrefix(raw, "set_vars:") && strings.Contains(raw, "="),
			strings.HasPrefix(raw, "page:set:") && len(raw) > len("page:set:"),
			strings.HasPrefix(raw, "copy:") && len(raw) > len("copy:"),
			strings.HasPrefix(raw, "open_url:") && webURL(strings.TrimPrefix(raw, "open_url:")),
			strings.HasPrefix(raw, "set_var:") && strings.Contains(raw, "="),
			strings.HasPrefix(raw, "set_view:") && strings.Contains(raw, "="):
			continue
		case IsTriggerAction(raw):
			continue
		default:
			out = append(out, fmt.Sprintf("按钮 %q 的 action %q 无效（支持 refresh、detail、toggle_desktop、page:*、copy:、open_url:、set_var:、set_vars、set_view:、fabric:<组件>/<操作>、command:<命令ID>）", a.Label, raw))
		}
	}
	return out
}
