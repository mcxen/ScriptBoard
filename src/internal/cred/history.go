package cred

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	maxHistoryTotal   = 200
	maxHistoryPerCred = 50
	historyFileName   = "cred-history.json"
)

// AuthEvent is one redacted observability record describing an auth check,
// invalidation trigger, recovery attempt, and optional request replay outcome.
type AuthEvent struct {
	Timestamp     int64  `json:"timestamp"`
	CredID        string `json:"credId"`
	Trigger       string `json:"trigger"`
	OriginURL     string `json:"originUrl,omitempty"`
	HTTPStatus    int    `json:"httpStatus,omitempty"`
	FailureKind   string `json:"failureKind,omitempty"`
	FailureDetail string `json:"failureDetail,omitempty"`
	RedirectHost  string `json:"redirectHost,omitempty"`
	Method        string `json:"method,omitempty"` // silent_webview | webview | browser | ego | cdp | manual
	DurationMs    int64  `json:"durationMs"`
	Outcome       string `json:"outcome"` // recovered | pending_login | cancelled | failed | backoff | rate_limited | network_error | imported | cleared
	ReplayOK      *bool  `json:"replayOk,omitempty"`
	ReplayStatus  int    `json:"replayStatus,omitempty"`
	Error         string `json:"error,omitempty"`
}

// ChangeEvent provides context for host listeners (e.g. app.onCredentialUpdated)
// so request-level recoveries do not double-trigger the replaying component.
type ChangeEvent struct {
	CredID       string
	Source       string // roundtrip_recover | js_login | manual_import | ui_login | spec_save | clear | status
	Trigger      string
	SourcePlugin string
	Ready        bool
}

// Explanation answers "why did login drop, did it auto-refresh, and when did it last succeed?"
type Explanation struct {
	ID                  string      `json:"id"`
	Name                string      `json:"name,omitempty"`
	Status              string      `json:"status"`
	StatusLabel         string      `json:"statusLabel"`
	HasSecret           bool        `json:"hasSecret"`
	Why                 string      `json:"why"`
	AutoRefreshEnabled  bool        `json:"autoRefreshEnabled"`
	SilentRefresh       bool        `json:"silentRefresh"`
	PromptOnAuto        bool        `json:"promptOnAuto"`
	LastSuccessAt       int64       `json:"lastSuccessAt,omitempty"`
	LastFailureKind     string      `json:"lastFailureKind,omitempty"`
	LastRedirectHost    string      `json:"lastRedirectHost,omitempty"`
	BackoffUntil        int64       `json:"backoffUntil,omitempty"`
	BackoffRemainingSec int64       `json:"backoffRemainingSec,omitempty"`
	CancelCount         int         `json:"cancelCount,omitempty"`
	EarliestExpiresAt   int64       `json:"earliestExpiresAt,omitempty"`
	Expired             bool        `json:"expired,omitempty"`
	ExpiringSoon        bool        `json:"expiringSoon,omitempty"`
	ExpiredCookieNames  []string    `json:"expiredCookieNames,omitempty"`
	UsedBy              []string    `json:"usedBy,omitempty"`
	Recommendation      string      `json:"recommendation"`
	LastEvent           *AuthEvent  `json:"lastEvent,omitempty"`
	RecentEvents        []AuthEvent `json:"recentEvents,omitempty"`
}

func (e AuthEvent) redacted() AuthEvent {
	e.OriginURL = RedactURL(e.OriginURL)
	e.FailureDetail = RedactText(e.FailureDetail)
	e.RedirectHost = strings.ToLower(strings.TrimSpace(e.RedirectHost))
	e.Error = RedactText(e.Error)
	if e.Timestamp == 0 {
		e.Timestamp = time.Now().UnixMilli()
	}
	return e
}

func (v *Vault) historyPath() string {
	if v == nil || v.metaPath == "" {
		return ""
	}
	return filepath.Join(filepath.Dir(v.metaPath), historyFileName)
}

func (v *Vault) LoadHistory() ([]AuthEvent, error) {
	path := v.historyPath()
	if path == "" {
		return nil, nil
	}
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var events []AuthEvent
	if err := json.Unmarshal(b, &events); err != nil {
		return nil, nil
	}
	return events, nil
}

func (v *Vault) SaveHistory(events []AuthEvent) error {
	path := v.historyPath()
	if path == "" {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(events, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), ".cred-hist-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	_, werr := tmp.Write(append(b, '\n'))
	cerr := tmp.Close()
	if werr != nil || cerr != nil {
		_ = os.Remove(tmpName)
		return errors.Join(werr, cerr)
	}
	if err := os.Chmod(tmpName, 0o600); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return os.Rename(tmpName, path)
}

func appendHistoryLocked(history []AuthEvent, ev AuthEvent) []AuthEvent {
	ev = ev.redacted()
	history = append(history, ev)
	// Enforce per-cred cap.
	if ev.CredID != "" {
		count := 0
		for i := len(history) - 1; i >= 0; i-- {
			if history[i].CredID == ev.CredID {
				count++
				if count > maxHistoryPerCred {
					history = append(history[:i], history[i+1:]...)
				}
			}
		}
	}
	if len(history) > maxHistoryTotal {
		history = history[len(history)-maxHistoryTotal:]
	}
	return history
}

// History returns recent redacted authentication events (newest first).
// Pass empty id to return events across all credentials.
func (m *Manager) History(id string, limit int) []AuthEvent {
	if m == nil {
		return nil
	}
	id = strings.TrimSpace(id)
	if limit <= 0 || limit > maxHistoryTotal {
		limit = 20
	}
	m.mu.RLock()
	defer m.mu.RUnlock()
	var out []AuthEvent
	for i := len(m.history) - 1; i >= 0 && len(out) < limit; i-- {
		if id != "" && m.history[i].CredID != id {
			continue
		}
		out = append(out, m.history[i])
	}
	return out
}

// Explain builds a clear diagnostic summary for credential id answering why
// authentication is in its current state, whether automatic/silent refresh is
// enabled or backed off, and when the last successful auth occurred.
func (m *Manager) Explain(id string) (Explanation, bool) {
	if m == nil {
		return Explanation{}, false
	}
	id = strings.TrimSpace(id)
	m.mu.RLock()
	rec, ok := m.records[id]
	if !ok {
		m.mu.RUnlock()
		return Explanation{}, false
	}
	sec, hasSec := m.secrets[id]
	cooldown := m.cooldownUntil[id]
	cancels := m.cancelCount[id]
	var recent []AuthEvent
	for i := len(m.history) - 1; i >= 0 && len(recent) < 5; i-- {
		if m.history[i].CredID == id {
			recent = append(recent, m.history[i])
		}
	}
	m.mu.RUnlock()

	now := time.Now()
	applyCookieExpiry(&rec, sec, hasSec, now)
	exp := Explanation{
		ID:                 rec.Spec.ID,
		Name:               rec.Spec.Name,
		Status:             rec.Status,
		StatusLabel:        statusLabelZh(rec.Status),
		HasSecret:          rec.HasSecret,
		AutoRefreshEnabled: rec.Spec.Provider != ProviderManual && rec.Spec.Recover.EffectiveMaxReplays() > 0,
		SilentRefresh:      rec.Spec.Recover.ShouldTrySilent(),
		PromptOnAuto:       rec.Spec.Recover.AllowsPromptOnAuto(),
		LastSuccessAt:      rec.LastSuccessAt,
		LastFailureKind:    rec.LastFailureKind,
		LastRedirectHost:   rec.LastRedirectHost,
		CancelCount:        cancels,
		EarliestExpiresAt:  rec.EarliestExpiresAt,
		Expired:            rec.Expired,
		ExpiringSoon:       rec.ExpiringSoon,
		ExpiredCookieNames: append([]string(nil), rec.ExpiredCookieNames...),
		UsedBy:             append([]string(nil), rec.UsedBy...),
		RecentEvents:       recent,
	}
	if exp.LastSuccessAt == 0 && rec.HasSecret {
		exp.LastSuccessAt = rec.UpdatedAt
	}
	if cooldown.After(now) {
		exp.BackoffUntil = cooldown.UnixMilli()
		exp.BackoffRemainingSec = int64(cooldown.Sub(now).Seconds())
		if exp.BackoffRemainingSec < 1 {
			exp.BackoffRemainingSec = 1
		}
	}
	if len(recent) > 0 {
		ev := recent[0]
		exp.LastEvent = &ev
	}

	exp.Why, exp.Recommendation = buildExplanationCopy(rec, exp)
	return exp, true
}

func statusLabelZh(st string) string {
	switch st {
	case StatusReady:
		return "有效"
	case StatusAuthenticating:
		return "刷新中"
	case StatusPendingLogin:
		return "待用户登录"
	case StatusExpired:
		return "已失效"
	case StatusError:
		return "异常"
	default:
		return "未配置"
	}
}

func buildExplanationCopy(rec Record, exp Explanation) (why, recommend string) {
	switch rec.Status {
	case StatusReady:
		if exp.LastEvent != nil && exp.LastEvent.Outcome == "network_error" {
			return "凭据本身有效；最近一次请求因网络异常失败（已保留原有登录态与缓存）。", "检查网络或代理连接后重试。"
		}
		if exp.ExpiringSoon {
			return "凭据当前有效，但 Cookie 将在 24 小时内过期。", "建议提前刷新凭据以免请求中断。"
		}
		if exp.LastEvent != nil && exp.LastEvent.Outcome == "recovered" {
			return fmt.Sprintf("凭据有效，最近一次通过 %s 自动恢复成功。", exp.LastEvent.Method), "无需操作。"
		}
		return "凭据当前有效。", "无需操作。"
	case StatusAuthenticating:
		return "正在执行单飞登录或静默刷新，其余并发请求正在等待复用本次结果。", "请等待当前认证完成，或调用 cancel 终止。"
	case StatusPendingLogin:
		var reason string
		switch rec.LastFailureKind {
		case FailureSSORedirect:
			reason = fmt.Sprintf("接口触发 SSO 302 跳转至 %s", rec.LastRedirectHost)
		case FailureHTMLLogin:
			reason = "接口返回了 HTML 登录页"
		case FailureJSONError:
			reason = "接口返回了业务鉴权失效错误码"
		case FailureHTTPStatus:
			reason = fmt.Sprintf("接口返回 HTTP %d 鉴权失败", rec.LastStatusCode)
		default:
			if rec.LastError != "" {
				reason = rec.LastError
			} else {
				reason = "需要用户交互完成登录"
			}
		}
		if exp.BackoffRemainingSec > 0 && exp.CancelCount > 0 {
			why = fmt.Sprintf("%s；用户已取消登录（累计 %d 次），当前退避中（剩余 %ds 不自动弹窗）。", reason, exp.CancelCount, exp.BackoffRemainingSec)
		} else if exp.SilentRefresh && !exp.PromptOnAuto {
			why = fmt.Sprintf("%s；后台静默刷新未通过，为避免打扰未主动弹窗，已转为待用户登录。", reason)
		} else {
			why = fmt.Sprintf("%s；当前等待用户手动登录。", reason)
		}
		return why, "点击组件内登录/刷新按钮，或在「凭据管理」中完成登录（手动登录会立即跳过退避）。"
	case StatusExpired:
		if rec.LastFailureKind == FailureSSORedirect && rec.LastRedirectHost != "" {
			return fmt.Sprintf("登录态已失效：请求被重定向至 SSO 域 %s，且自动恢复未成功。", rec.LastRedirectHost), "请手动重新登录或同步浏览器 Cookie。"
		}
		if rec.LastError != "" {
			return "登录态已失效：" + rec.LastError, "请手动重新登录或重新导入凭据。"
		}
		if exp.Expired && len(exp.ExpiredCookieNames) > 0 {
			return fmt.Sprintf("登录态已失效：Cookie 已过期（%s）。", strings.Join(exp.ExpiredCookieNames, ", ")), "请重新登录或同步浏览器 Cookie。"
		}
		return "登录态已失效。", "请手动重新登录。"
	case StatusError:
		if rec.LastError != "" {
			return "凭据获取异常：" + rec.LastError, "检查登录地址、网络权限或改用手动导入/CDP 同步。"
		}
		return "凭据获取发生错误。", "检查配置后重试登录。"
	default:
		return "尚未配置或登录此凭据。", "点击登录或导入凭据。"
	}
}
