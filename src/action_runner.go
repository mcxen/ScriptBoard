package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/cmdrun"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/fabric"
	"scriptboard/src/internal/store"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// ActionRunner executes explicit user-initiated trigger actions ("fabric:..." and
// "command:...") from card buttons, menu entries and the Data Detail form.
// Its fields can be replaced in tests to intercept side effects.
type ActionRunner struct {
	RunCommand func(ctx context.Context, sp cmdrun.Spec, params map[string]string) (cmdrun.Record, error)
	RunFabric  func(ctx context.Context, compID, opName string, input any, opts fabric.InvokeOptions) (fabric.Envelope, error)
}

// resolveTriggerForScript validates a declared action against the calling
// script's own permissions and data() capabilities. A card may only invoke
// operations declared by its own data() (never other components' sinks).
func (a *app) resolveTriggerForScript(sc store.Script, raw string, params, input map[string]any) (engine.TriggerAction, error) {
	ta, ok := engine.ParseTriggerAction(raw, params, input)
	if !ok {
		return engine.TriggerAction{}, fmt.Errorf(tr("无效的动作声明：")+"%s", raw)
	}
	if ta.Kind == "fabric" {
		decl, _, _ := a.scriptDataCap(sc)
		if decl == nil {
			return engine.TriggerAction{}, errors.New(tr("该组件没有声明 data() 操作，无法执行 fabric 动作"))
		}
		if _, exists := decl.Operations[ta.Operation]; !exists {
			return engine.TriggerAction{}, fmt.Errorf(tr("data() 中未声明操作「%s」"), ta.Operation)
		}
		ownID := firstNonEmpty(strings.TrimSpace(decl.ID), sc.ID)
		if ta.Target != ownID && ta.Target != sc.ID && ta.Target != "self" {
			return engine.TriggerAction{}, fmt.Errorf(tr("卡片动作只能调用本组件自己的操作（%s）"), ownID)
		}
		ta.Target = ownID
		ta.ScriptID = sc.ID
	}
	return ta, nil
}

// dispatchTriggerAction validates on the calling thread, then executes once on a
// worker goroutine and posts toast feedback + a read-only card refresh.
// Never called by render() or background timers.
func (a *app) dispatchTriggerAction(sc store.Script, raw string, params, input map[string]any) {
	ta, err := a.resolveTriggerForScript(sc, raw, params, input)
	if err != nil {
		a.pushToast(tr("无法执行操作"), err.Error(), "error", "", nil)
		a.bump()
		return
	}
	meta, _ := a.metaOf(sc)
	vars := a.varsOf(sc, meta)
	a.startTrigger(sc, ta.Expand(vars), meta, vars)
}

func (a *app) startTrigger(sc store.Script, ta engine.TriggerAction, meta engine.Meta, vars map[string]string) {
	saved, found := a.store.Script(sc.ID)
	if !found || saved.Source != sc.Source || !a.componentConfig(saved).Enabled || !a.supported(saved) {
		return
	}
	sc = saved
	if a.set.Offline || a.store.Settings().Offline {
		a.pushToast(tr("离线模式已开启"), tr("离线模式下不会执行操作"), "info", "", nil)
		a.bump()
		return
	}
	timeout := 30 * time.Second
	var execute func(context.Context) (string, string, string)
	lockKey := ta.LockKey()
	if ta.Kind == "command" {
		sp, exists := a.store.Command(ta.Target)
		if !exists {
			a.pushToast(tr("找不到命令"), ta.Target, "error", "", nil)
			a.bump()
			return
		}
		if isMobile() {
			a.pushToast(tr("仅桌面端可用"), tr("执行本机命令仅支持桌面端"), "error", "", nil)
			a.bump()
			return
		}
		if !cmdrun.IsTrustedBuiltin(sp) {
			if !slices.Contains(meta.Needs, caps.Exec) {
				a.pushToast(tr("缺少 exec 声明"), tr("请在脚本 meta().needs 中声明 \"exec\" 并保存，然后在编辑页点击授权。"), "error", "", nil)
				a.bump()
				return
			}
			if !a.granted(sc, caps.Exec) || !a.store.Settings().AllowExec {
				a.pushToast(tr("未授权执行程序"), tr("请先在组件编辑页授权「执行程序」，并在设置中开启允许 exec。"), "error", "", nil)
				a.bump()
				return
			}
		}
		timeout = sp.TimeoutDuration() + 5*time.Second
		execute = func(ctx context.Context) (string, string, string) {
			return a.execCommandTrigger(ctx, sp, ta.Params)
		}
	} else {
		if a.fabricStageBusy[lockKey] {
			return
		}
		a.fabricStageBusy[lockKey] = true
		invoke := a.actionRunner.RunFabric
		if invoke == nil {
			invoke = a.ensureFabricService().Invoke
		}
		execute = func(ctx context.Context) (string, string, string) {
			input := ta.Input
			if input == nil {
				input = ta.Params
			}
			opts := fabric.InvokeOptions{ScriptID: ta.ScriptID, Vars: vars, Params: ta.Params, BypassCache: true}
			return fabricFeedback(invoke(ctx, ta.Target, ta.Operation, input, opts))
		}
		a.bump()
	}
	run := func() {
		ctx, cancel := context.WithTimeout(context.Background(), timeout)
		defer cancel()
		title, desc, kind := execute(ctx)
		a.post(func() {
			if ta.Kind == "fabric" {
				delete(a.fabricStageBusy, lockKey)
			} else {
				a.refreshCommandConsumers(ta.Target)
			}
			a.pushToast(title, desc, kind, "", nil)
			if fresh, exists := a.store.Script(sc.ID); exists && fresh.Source == sc.Source {
				a.refreshScriptReadOnly(fresh)
				a.syncMenuBar()
			}
		})
	}
	if a.win == nil && !a.revMounted.Load() {
		run()
		return
	}
	go run()
}

// refreshScriptReadOnly refreshes only affected read-only sources after a write
// (declared meta.refreshSources, or short-TTL sources) while leaving other cached
// sources (auth/homes/devices/scenes) on their normal cache TTL.
func (a *app) refreshScriptReadOnly(sc store.Script) {
	if !a.componentConfig(sc).Enabled || sc.IsBar() || sc.IsTable() {
		return
	}
	meta, err := a.metaOf(sc)
	if err != nil {
		return
	}
	_, vals := a.viewOf(sc.ID, meta.Dims)
	only := map[string]bool{}
	for _, name := range meta.RefreshSources {
		if _, ok := meta.Sources[name]; ok {
			only[name] = true
		}
	}
	if len(meta.RefreshSources) == 0 {
		for name, src := range meta.Sources {
			if strings.Contains(strings.ToLower(name), "auth") {
				continue
			}
			if meta.Live != nil && slices.Contains(meta.Live.Sources, name) || src.TTL > 0 && src.TTL <= 10 {
				only[name] = true
			}
		}
	}
	a.dropComponentRuns(sc.ID)
	a.ensureSources(a.runKeyOf(sc.ID, sc, meta, vals), sc, vals, only)
}

func (a *app) execCommandTrigger(ctx context.Context, sp cmdrun.Spec, params map[string]any) (title, desc, kind string) {
	strParams := make(map[string]string, len(params))
	for key, value := range params {
		strParams[key] = fmt.Sprint(value)
	}
	run := a.actionRunner.RunCommand
	var rec cmdrun.Record
	var err error
	if run != nil {
		rec, err = run(ctx, sp, strParams)
	} else {
		rec, err = a.cmdRunner.Run(ctx, sp, strParams, "script-action")
	}
	if err != nil {
		return tr("执行失败"), shortActionMsg(err.Error(), 160), "error"
	}
	if !rec.OK {
		msg := strings.TrimSpace(rec.Error)
		if msg == "" {
			msg = fmt.Sprintf("exit code %d", rec.ExitCode)
		}
		return fmt.Sprintf(tr("「%s」执行失败"), sp.Name), shortActionMsg(msg, 160), "error"
	}
	summary := strings.TrimSpace(rec.Stdout)
	if summary == "" {
		summary = fmt.Sprintf(tr("耗时 %d ms"), rec.DurationMs)
	}
	return fmt.Sprintf(tr("「%s」已完成"), sp.Name), shortActionMsg(summary, 140), "success"
}

func fabricFeedback(env fabric.Envelope, err error) (title, desc, kind string) {
	if err != nil {
		return tr("操作执行失败"), shortActionMsg(err.Error(), 150), "error"
	}
	if env.Error != nil {
		return tr("操作执行失败"), shortActionMsg(env.Error.Message, 150), "error"
	}
	desc = summarizeActionData(env.Data)
	if data, ok := env.Data.(map[string]any); ok && data["ok"] == false {
		return tr("操作执行失败"), desc, "error"
	}
	if desc == "" {
		desc = fmt.Sprintf(tr("已完成（%d ms）"), env.Meta.LatencyMs)
	}
	return tr("操作已完成"), desc, "success"
}

// runFabricFromDetail executes a Fabric operation from the Data Detail form with
// explicit one-shot input values and current component vars, then refreshes the
// card's read-only sources and shows a toast result.
func (a *app) runFabricFromDetail(sc store.Script, compID, opName string, opSpec fabric.OperationSpec, form map[string]string, useJSONInput bool) {
	input := map[string]any{}
	if useJSONInput {
		trimmed := firstNonEmpty(strings.TrimSpace(form["__json"]), "{}")
		if err := json.Unmarshal([]byte(trimmed), &input); err != nil || input == nil {
			a.pushToast(tr("参数 JSON 格式错误"), tr("请输入 JSON 对象"), "error", "", nil)
			a.bump()
			return
		}
	} else {
		for _, f := range opSpec.InputFields {
			raw := form[f.Key]
			if f.Type != "password" {
				raw = strings.TrimSpace(raw)
			}
			if raw == "" && f.Required {
				a.pushToast(tr("缺少必填参数"), f.Label+" ("+f.Key+")", "error", "", nil)
				a.bump()
				return
			}
			if raw == "" {
				continue
			}
			switch f.Type {
			case "number":
				n, err := strconv.ParseFloat(raw, 64)
				if err != nil {
					a.pushToast(tr("参数格式错误"), f.Label+" 需要数字", "error", "", nil)
					a.bump()
					return
				}
				input[f.Key] = n
			case "boolean":
				input[f.Key] = raw == "true"
			default:
				input[f.Key] = raw
			}
		}
	}
	meta, _ := a.metaOf(sc)
	ta := engine.TriggerAction{Kind: "fabric", ScriptID: sc.ID, Target: compID, Operation: opName, Input: input}
	a.startTrigger(sc, ta, meta, a.varsOf(sc, meta))
}

func summarizeActionData(data any) string {
	switch v := data.(type) {
	case map[string]any:
		for _, k := range []string{"message", "msg", "summary", "status"} {
			if s, ok := v[k].(string); ok && strings.TrimSpace(s) != "" {
				return shortActionMsg(s, 120)
			}
		}
		if name, ok := v["name"].(string); ok && v["value"] != nil {
			return shortActionMsg(fmt.Sprintf("%s = %v", name, v["value"]), 120)
		}
		if okFlag, exists := v["ok"].(bool); exists {
			if okFlag {
				return tr("已下发，设备响应成功")
			}
			return tr("设备返回失败")
		}
	case string:
		return shortActionMsg(v, 120)
	}
	return ""
}

func shortActionMsg(s string, max int) string {
	s = strings.Join(strings.Fields(s), " ")
	r := []rune(s)
	if len(r) > max {
		return string(r[:max]) + "…"
	}
	return s
}

func (a *app) fabricDraftState(sc store.Script, opName string, spec fabric.OperationSpec) (map[string]string, bool) {
	key := sc.ID + "|" + opName
	m, exists := a.fabricFormDrafts[key]
	if !exists {
		m = map[string]string{}
		meta, _ := a.metaOf(sc)
		vars := a.varsOf(sc, meta)
		for _, field := range meta.Vars {
			if field.Type == "password" {
				delete(vars, field.Key)
			}
		}
		for _, f := range spec.InputFields {
			m[f.Key] = firstNonEmpty(f.Default, vars[f.Key])
			if f.Type == "boolean" {
				m[f.Key] = strconv.FormatBool(engine.BoolValue(m[f.Key]))
			}
		}
		a.fabricFormDrafts[key] = m
		a.fabricJSONMode[key] = len(spec.InputFields) == 0
	}
	return m, a.fabricJSONMode[key]
}

func (a *app) renderFabricOpForm(sc store.Script, compID, opName string, spec fabric.OperationSpec) {
	p := pal()
	draft, jsonMode := a.fabricDraftState(sc, opName, spec)
	key := sc.ID + "|" + opName
	ui.Column().Style(s.Width(s.Fill), s.Padding(14, 18), s.Gap(10), s.BorderWidth(0, 0, 1, 0), s.BorderColor(p.hairline)).Children(func() {
		ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(8), s.Wrap(true)).Children(func() {
			title := tr("参数（仅本次运行生效）")
			ui.Text(title).Style(s.FontSize(fsSmall), s.FontWeight(500), s.TextColor(p.text))
			if spec.IsWrite() {
				ui.Text(tr("确认后手动下发，不会被定时刷新重复执行")).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
			}
			ui.Spacer()
			if len(spec.InputFields) > 0 {
				modeLabel := tr("JSON 输入")
				if jsonMode {
					modeLabel = tr("表单输入")
				}
				btn(modeLabel).Key("fab-input-mode:" + sc.ID + ":" + opName).OnClick(func() {
					a.fabricJSONMode[key] = !jsonMode
					a.bump()
				})
			}
		})
		if jsonMode {
			cur := draft["__json"]
			if cur == "" {
				cur = "{}"
				draft["__json"] = cur
			}
			st := a.ensureInputDraft("fab-json:"+sc.ID+":"+opName, cur)
			a.syncInputDraft("fab-json:"+sc.ID+":"+opName, cur)
			boundTextInput(st.draft, `{"key":"value"}`, false, func() {
				draft["__json"] = st.draft.Peek()
			}).Capitalize(ui.CapitalizeNone).Autocorrect(false).Key("fab-json-input:"+sc.ID+":"+opName).Label(tr("JSON 参数")).Style(s.Width(s.Fill), s.Font("monospace"), s.FontSize(fsSmall))
			ui.Row().Style(s.Gap(8)).Children(func() {
				btn(tr("填入当前组件参数")).Key("fab-fill-vars:" + sc.ID).OnClick(func() {
					meta, _ := a.metaOf(sc)
					vars := a.varsOf(sc, meta)
					for _, field := range meta.Vars {
						if field.Type == "password" {
							delete(vars, field.Key)
						}
					}
					b, _ := json.Marshal(vars)
					txt := string(b)
					draft["__json"] = txt
					a.syncInputDraft("fab-json:"+sc.ID+":"+opName, txt)
					st.draft.Set(txt)
					a.bump()
				})
			})
		} else {
			for _, f := range spec.InputFields {
				fieldKey := key + "|" + f.Key
				labelText := firstNonEmpty(f.Label, f.Key)
				if f.Required {
					labelText += " *"
				}
				ui.Column().Key("fab-field:"+fieldKey).Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
					ui.Text(labelText).Style(s.FontSize(fsTiny), s.TextColor(p.muted))
					val := draft[f.Key]
					switch f.Type {
					case "boolean":
						a.boundSwitch("fab-bool:"+fieldKey, func() bool {
							a.trackUI()
							return draft[f.Key] == "true"
						}, func(on bool) {
							draft[f.Key] = strconv.FormatBool(on)
							a.bump()
						}).Label(labelText)
					default:
						isPw := f.Type == "password"
						st := a.ensureInputDraft("fab-field:"+fieldKey, val)
						a.syncInputDraft("fab-field:"+fieldKey, val)
						boundTextInput(st.draft, f.Placeholder, isPw, func() {
							draft[f.Key] = st.draft.Peek()
						}).Capitalize(ui.CapitalizeNone).Autocorrect(false).Key("fab-input:" + fieldKey).Label(labelText).Style(s.Width(s.Fill))
					}
				})
			}
		}
		ui.Row().Style(s.Align(s.Center), s.Gap(10)).Children(func() {
			if !a.isFabricOpBusy(compID, opName) {
				label := tr("运行并缓存")
				if spec.IsWrite() {
					label = tr("执行操作")
				}
				btn(label).Key("fab-form-run:" + sc.ID + ":" + opName).OnClick(func() {
					a.runFabricFromDetail(sc, compID, opName, spec, draft, jsonMode)
				})
			} else {
				hint(tr("正在执行…"))
			}
		})
	})
}

func cardActionListLimitForHeight(boxHeight float32) int {
	switch {
	case boxHeight >= 250:
		return 3
	case boxHeight >= 225:
		return 2
	default:
		return 1
	}
}
