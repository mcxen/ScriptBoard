package main

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// Scripts and BAR files contribute declarations, not different forms or
// preference stores. Data normalization stays in their existing adapters.
type componentParam struct {
	key, label, kind, placeholder, help string
	required                            bool
	options                             []bar.InputOption
}

func parameterControlLabel(label string) string { return tr("输入参数") + " · " + trMeta(label) }

func scriptParamFields(m engine.Meta) []componentParam {
	out := make([]componentParam, 0, len(m.Vars))
	for _, v := range m.Vars {
		p := componentParam{key: v.Key, label: firstNonEmpty(v.Label, v.Key), kind: v.Type, placeholder: firstNonEmpty(v.Placeholder, v.Default), help: v.Help}
		for _, o := range v.Options {
			p.options = append(p.options, bar.InputOption{Label: o.Label, Value: o.Value})
		}
		out = append(out, p)
	}
	return out
}
func barParamFields(sp bar.Spec) []componentParam {
	out := make([]componentParam, 0, len(sp.Inputs))
	for _, v := range sp.Inputs {
		out = append(out, componentParam{key: v.Name, label: firstNonEmpty(v.Label, v.Name), kind: v.Type, placeholder: v.Default, help: v.Help, required: v.Required, options: v.Options})
	}
	return out
}

// The controls always show the canonical, already-persisted input. Edits do
// not wait for Return, Apply, a blur event or a source save.
func (a *app) componentParameterForm(sc store.Script, fields []componentParam, values func() map[string]string) {
	p := pal()
	scope := "var:"
	if sc.IsBar() {
		scope = "bar:"
	}
	if a.barInputDrafts == nil {
		a.barInputDrafts = map[string]map[string]string{}
	}
	if a.barInputDrafts[sc.ID] == nil {
		a.barInputDrafts[sc.ID] = map[string]string{}
	}
	for _, field := range fields {
		if field.key == "" {
			continue
		}
		key := scope + sc.ID + ":" + field.key
		ui.Column().Key("parameter:"+key).Style(s.Width(s.Fill), s.Gap(4)).Children(func() {
			ui.Row().Style(s.Width(s.Fill), s.Align(s.Center), s.Gap(6)).Children(func() {
				ui.Text(trMeta(field.label)).Style(s.Grow(1), s.MinWidth(0), s.FontSize(fsSmall), s.TextColor(p.muted))
				if field.required {
					ui.Text(tr("必填")).Style(s.FontSize(fsTiny), s.TextColor(p.faint))
				}
			})
			switch {
			case field.kind == "boolean":
				a.boundSwitch(key, func() bool {
					a.trackUI()
					return engine.BoolValue(values()[field.key])
				}, func(on bool) {
					a.setVar(sc, field.key, strconv.FormatBool(on))
				}).Label(parameterControlLabel(field.label))
			case field.kind == "multi" || field.kind == "multiselect":
				selected := engine.MultiValues(values()[field.key])
				ui.Row().Style(s.Width(s.Fill), s.Wrap(true), s.Gap(6)).Children(func() {
					for _, opt := range field.options {
						on := slices.Contains(selected, opt.Value)
						bg, fg, bc := p.chip, p.text, p.hairline
						if on {
							bg, fg, bc = p.text, p.card, p.text
						}
						b := ui.ButtonBase().Key("multi-chip:"+key+":"+opt.Value).Label(trMeta(opt.Label)).
							Style(s.Height(28), s.Padding(0, 11), s.Radius(14), s.Background(bg), s.BorderWidth(1), s.BorderColor(bc), s.Align(s.Center), s.Justify(s.Center), s.Cursor(s.CursorPointer), s.Hover(s.Opacity(.85)))
						b.Children(func() {
							ui.Text(trMeta(opt.Label)).Style(s.FontSize(12), s.FontWeight(500), s.TextColor(fg), s.SingleLine(true))
						})
						b.OnClick(func() { a.toggleMultiValue(sc, field.key, opt.Value) })
					}
				})
			case len(field.options) > 0:
				labels := make([]string, len(field.options))
				for i, opt := range field.options {
					labels[i] = trMeta(firstNonEmpty(opt.Label, opt.Value))
				}
				idx := func() int {
					a.trackUI()
					val := values()[field.key]
					return max(0, slices.IndexFunc(field.options, func(o bar.InputOption) bool { return o.Value == val }))
				}
				set := func(i int) { a.writeComponentParam(sc, field.key, field.options[i].Value, false) }
				if len(labels) <= 4 {
					ui.Dynamic(func() { i := idx(); choose(&i, func() { set(i) }, labels...) })
				} else {
					a.boundSelect(key, labels, idx, set).Label(parameterControlLabel(field.label))
				}
			case field.kind == "boolean":
				a.boundSwitch(key, func() bool { a.trackUI(); v := values()[field.key]; return v == "1" || strings.EqualFold(v, "true") }, func(on bool) {
					value := "false"
					if on {
						value = "true"
					}
					a.writeComponentParam(sc, field.key, value, false)
				}).Label(parameterControlLabel(field.label))
			default:
				value := values()[field.key]
				st := a.ensureInputDraft(key, value)
				a.syncInputDraft(key, value)
				a.barInputDrafts[sc.ID][field.key] = value
				// Watch other windows/settings reloads without remounting a focused input.
				ui.Watch(func() string { a.trackUI(); return values()[field.key] }, func(v, _ string) { a.syncInputDraft(key, v) })
				boundTextInput(st.draft, field.placeholder, field.kind == "password", func() {
					v := st.draft.Peek()
					if st.committed.Peek() == v {
						return
					}
					if !a.writeComponentParam(sc, field.key, v, true) {
						st.draft.Set(values()[field.key])
						return
					}
					st.committed.Set(v)
				}).OnSubmit(func() { a.flushComponentParam(sc.ID) }).Key("parameter-input:"+key).Label(parameterControlLabel(field.label)).Style(s.Width(s.Fill), s.MinWidth(0))
			}
			if field.help != "" {
				hint(trMeta(field.help))
			}
		})
	}
}

type pendingParamRender struct {
	before map[string]string
	cancel func()
}

// The database is updated on every accepted edit. Only provider invalidation
// is coalesced while typing, so an unrelated paint cannot execute partial
// input or start one provider per open window. All mutations run on the UI thread.
func (a *app) pendingComponentParam(id string) *pendingParamRender {
	if v, ok := a.pendingParams.Load(id); ok {
		return v.(*pendingParamRender)
	}
	return nil
}
func (a *app) runtimeParams(id string) map[string]string {
	if p := a.pendingComponentParam(id); p != nil {
		return p.before
	}
	return a.currentSettings().ParamsFor(id)
}
func (a *app) writeComponentParam(sc store.Script, key, value string, text bool) bool {
	if key == "" {
		return false
	}
	return a.writeComponentParams(sc, map[string]string{key: value}, text)
}

func (a *app) writeComponentParams(sc store.Script, updates map[string]string, text bool) bool {
	if sc.ID == "" || len(updates) == 0 {
		return false
	}
	if _, ok := a.store.Script(sc.ID); !ok {
		return false
	}
	before := a.componentConfig(sc).Params
	params := make(map[string]string, len(before)+len(updates))
	maps.Copy(params, before)
	maps.Copy(params, updates)
	if maps.Equal(params, before) {
		return true
	}
	next := a.set
	base := a.componentConfig(sc)
	base.Params = params
	next.UpdateComponent(sc, func(config *store.ComponentConfig) {
		*config = base
	})
	if !a.commitSurfaceSettings(next) {
		return false
	}
	scope := "var:"
	if sc.IsBar() {
		scope = "bar:"
	}
	for key, value := range updates {
		if a.barInputDrafts[sc.ID] != nil {
			a.barInputDrafts[sc.ID][key] = value
		}
		a.syncInputDraft(scope+sc.ID+":"+key, value)
	}
	if prev := a.pendingComponentParam(sc.ID); prev != nil {
		before = prev.before
		if prev.cancel != nil {
			prev.cancel()
		}
	}
	p := &pendingParamRender{before: maps.Clone(before)}
	a.pendingParams.Store(sc.ID, p)
	finish := func() {
		if a.pendingComponentParam(sc.ID) == p {
			a.flushComponentParam(sc.ID)
		}
	}
	switch {
	case text && a.scheduleParamIdle != nil:
		p.cancel = a.scheduleParamIdle(finish)
	case text && a.win != nil:
		timer := time.AfterFunc(160*time.Millisecond, func() { a.postQuiet(finish) })
		p.cancel = func() { timer.Stop() }
	default:
		finish()
	}
	return true
}
func (a *app) cancelComponentParam(id string) {
	if p := a.pendingComponentParam(id); p != nil {
		if p.cancel != nil {
			p.cancel()
		}
		a.pendingParams.Delete(id)
	}
}
func (a *app) flushComponentParam(id string) {
	if a.pendingComponentParam(id) == nil {
		return
	}
	a.cancelComponentParam(id)
	sc, ok := a.store.Script(id)
	if !ok {
		return
	}
	if sc.IsBar() {
		delete(a.barCachedSnaps, id)
		if inst := a.barInsts[id]; inst != nil && a.componentConfig(sc).Enabled {
			if sp, err := a.barSpecOf(sc); err == nil {
				inst.UpdateInputs(a.barInputs(id, sp), curLang())
			}
		}
		a.bumpBarFor(id)
	} else {
		a.dropComponentRuns(id)
		if a.draft.ID == id && a.draftHasLocalEdits() {
			a.dropComponentRuns(draftKey)
		}
		a.bump()
	}
}
