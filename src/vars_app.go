package main

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// varsOf is the value of each of the script's variables: the user's choice, or
// the script's default.
func (a *app) varsOf(sc store.Script, m engine.Meta) map[string]string {
	return engine.ResolveVars(m.Vars, a.set.ScriptVars[sc.ID])
}

// varSuffix tells the runs of a script apart by the values of its variables, so
// that a new choice never shows an old result. Password variables are hashed so
// raw secrets never appear in run keys.
func (a *app) varSuffix(sc store.Script, m engine.Meta) string {
	if len(m.Vars) == 0 {
		return ""
	}
	vals := a.varsOf(sc, m)
	var b strings.Builder
	for _, v := range m.Vars {
		val := vals[v.Key]
		if v.Type == "password" && val != "" {
			sum := sha256.Sum256([]byte(val))
			val = hex.EncodeToString(sum[:8])
		}
		fmt.Fprintf(&b, "|%s=%s", v.Key, val)
	}
	return b.String()
}

// runKeyOf is the key of the run of sc with the values of its dimensions and
// variables.
func (a *app) runKeyOf(id string, sc store.Script, m engine.Meta, vals map[string]float64) string {
	return runKey(id, m.Dims, vals) + a.varSuffix(sc, m)
}

// setVar keeps the user's choice of a variable, and runs the script again with
// it.
func (a *app) setVar(sc store.Script, key, value string) {
	if a.set.ScriptVars == nil {
		a.set.ScriptVars = map[string]map[string]string{}
	}
	if a.set.ScriptVars[sc.ID] == nil {
		a.set.ScriptVars[sc.ID] = map[string]string{}
	}
	a.set.ScriptVars[sc.ID][key] = value
	if err := a.store.SetSettings(a.set); err != nil {
		a.set = a.store.Settings()
	}
	if a.barInputDrafts != nil && a.barInputDrafts[sc.ID] != nil {
		a.barInputDrafts[sc.ID][key] = value
	}
	a.syncInputDraft("var:"+sc.ID+":"+key, value)
	a.invalidate(sc.ID)
	a.invalidate(draftKey)
}

type inputDraft struct {
	draft     *ui.Signal[string]
	committed *ui.Signal[string]
}

func (a *app) ensureInputDraft(scopeKey, curVal string) *inputDraft {
	if a.inputDrafts == nil {
		a.inputDrafts = map[string]*inputDraft{}
	}
	st, ok := a.inputDrafts[scopeKey]
	if !ok {
		st = &inputDraft{
			draft:     ui.NewSignal(curVal),
			committed: ui.NewSignal(curVal),
		}
		a.inputDrafts[scopeKey] = st
	}
	return st
}

func (a *app) syncInputDraft(scopeKey, curVal string) {
	if a.inputDrafts == nil {
		return
	}
	st, ok := a.inputDrafts[scopeKey]
	if !ok {
		return
	}
	prev := st.committed.Peek()
	if curVal != prev {
		if st.draft.Peek() == prev {
			st.draft.Set(curVal)
		}
		st.committed.Set(curVal)
	}
}

func boundTextInput(sig *ui.Signal[string], placeholder string, password bool, onChange ...func()) *ui.TextInputElement {
	if isMac() && !password {
		var inp *ui.TextInputElement
		macBevel(ui.Row().Style(s.Background(macWhite), s.Padding(0, 4), s.Height(26), s.Align(s.Center)), true).Children(func() {
			inp = ui.TextInputBase(sig).Placeholder(placeholder).OnChange(func() {
				callAll(onChange)
			})
			inp.Style(s.FontSize(fsBody), s.Grow(1), s.MinWidth(0))
		})
		return inp
	}
	inp := ui.TextInput(sig).Placeholder(placeholder).OnChange(func() {
		callAll(onChange)
	})
	if password {
		inp = inp.Password(true)
	}
	return inp
}

// boundSelect renders a persistent select control whose selection signal is
// created with the current value and synchronized via ui.Watch so background UI
// bumps never tear down an open dropdown popup while the user is choosing.
func (a *app) boundSelect(_ string, labels []string, liveIdx func() int, onPick func(int)) ui.Element {
	if len(labels) == 0 {
		return ui.Row()
	}
	clampIdx := func(i int) int {
		if i < 0 || i >= len(labels) {
			return 0
		}
		return i
	}
	sig := ui.NewSignal(labels[clampIdx(liveIdx())])
	ui.Watch(func() int {
		return clampIdx(liveIdx())
	}, func(i, _ int) {
		want := labels[clampIdx(i)]
		if sig.Peek() != want {
			sig.Set(want)
		}
	})
	if isMac() {
		return ui.Row().Children(func() {
			ui.Dynamic(func() {
				cur := sig.Get()
				idx := 0
				for i, lbl := range labels {
					if lbl == cur {
						idx = i
						break
					}
				}
				macSegmented(&idx, func() {
					sig.Set(labels[clampIdx(idx)])
					if onPick != nil {
						onPick(idx)
					}
				}, labels...)
			})
		})
	}
	return ui.Select(sig, labels).OnChange(func() {
		picked := sig.Peek()
		for i, lbl := range labels {
			if lbl == picked {
				if onPick != nil {
					onPick(i)
				}
				break
			}
		}
	}).Style(s.Height(28), s.MaxWidth(s.Fill))
}

// boundSwitch renders a toggle whose signal syncs reactively via ui.Watch
// without tearing down the element on unrelated background updates.
func (a *app) boundSwitch(_ string, liveVal func() bool, onToggle func(bool)) ui.Element {
	sig := ui.NewSignal(liveVal())
	ui.Watch(liveVal, func(v, _ bool) {
		if sig.Peek() != v {
			sig.Set(v)
		}
	})
	if isMac() {
		return ui.Row().Children(func() {
			ui.Dynamic(func() {
				cur := sig.Get()
				macCheck(&cur, func() {
					sig.Set(cur)
					if onToggle != nil {
						onToggle(cur)
					}
				})
			})
		})
	}
	return ui.Switch(sig, "").OnChange(func() {
		if onToggle != nil {
			onToggle(sig.Peek())
		}
	})
}

func varsSchemaKey(vars []engine.Var) string {
	if len(vars) == 0 {
		return ""
	}
	var b strings.Builder
	for _, v := range vars {
		fmt.Fprintf(&b, "%s|%s|%s|%s|%s|%d;", v.Key, v.Label, v.Type, v.Default, v.Placeholder, len(v.Options))
		for _, o := range v.Options {
			fmt.Fprintf(&b, "%s=%s,", o.Value, o.Label)
		}
	}
	return b.String()
}

// varRow is the switch or text/password editor for each of the script's
// variables: a city, a currency pair, or a cookie/token. A script with none
// draws nothing.
func (a *app) varRow(sc store.Script, m engine.Meta) {
	if len(m.Vars) == 0 {
		return
	}
	p := pal()
	vals := a.varsOf(sc, m)
	if a.barInputDrafts == nil {
		a.barInputDrafts = map[string]map[string]string{}
	}
	if a.barInputDrafts[sc.ID] == nil {
		a.barInputDrafts[sc.ID] = map[string]string{}
	}
	drafts := a.barInputDrafts[sc.ID]

	for _, v := range m.Vars {
		v := v
		name := v.Label
		if name == "" {
			name = v.Key
		}
		if len(v.Options) == 0 {
			curVal := vals[v.Key]
			scopeKey := "var:" + sc.ID + ":" + v.Key
			st := a.ensureInputDraft(scopeKey, curVal)
			a.syncInputDraft(scopeKey, curVal)
			drafts[v.Key] = st.draft.Peek()
			ph := v.Placeholder
			if ph == "" {
				ph = v.Default
			}
			ui.Row().Key("var:"+sc.ID+":"+v.Key).Style(s.Align(s.Center), s.Gap(8)).Children(func() {
				ui.Text(name).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
				onDraftChange := func() {
					drafts[v.Key] = st.draft.Peek()
				}
				onDraftSubmit := func() {
					val := st.draft.Peek()
					drafts[v.Key] = val
					st.committed.Set(val)
					a.setVar(sc, v.Key, val)
				}
				ui.Column().Style(s.Grow(1), s.MinWidth(0)).Children(func() {
					boundTextInput(st.draft, ph, v.Type == "password", onDraftChange).
						OnSubmit(onDraftSubmit).
						Key("var-in:" + sc.ID + ":" + v.Key).
						Style(s.Width(s.Fill))
				})
				ui.Show(func() bool {
					return st.draft.Get() != st.committed.Get()
				}, func() {
					primaryBtn(tr("应用")).OnClick(func() {
						onDraftSubmit()
					})
				})
			})
			continue
		}

		ui.Row().Key("var:"+sc.ID+":"+v.Key).Style(s.Align(s.Center), s.Gap(8)).Children(func() {
			ui.Text(name).Style(s.FontSize(fsSmall), s.TextColor(p.muted))
			labels := make([]string, len(v.Options))
			for i, o := range v.Options {
				labels[i] = o.Label
			}
			liveIdx := func() int {
				a.trackUI()
				curVals := a.varsOf(sc, m)
				for i, o := range v.Options {
					if o.Value == curVals[v.Key] {
						return i
					}
				}
				return 0
			}
			if len(labels) > 4 {
				a.boundSelect("var-sel:"+sc.ID+":"+v.Key, labels, liveIdx, func(idx int) {
					a.setVar(sc, v.Key, v.Options[idx].Value)
				})
			} else {
				ui.Dynamic(func() {
					idx := liveIdx()
					choose(&idx, func() {
						a.setVar(sc, v.Key, v.Options[idx].Value)
					}, labels...)
				})
			}
		})
	}
}

// resetData forgets what the script has read and kept: the responses and the
// history of each of its sources (for every value of its variables), its saved
// results, and the samples of its data sources. Its next run asks the network
// afresh, so an old reading never sits beside a new one.
func (a *app) resetData(sc store.Script) error {
	m, err := a.metaOf(sc)
	if err != nil {
		// A script that does not compile has no sources to forget, but its
		// saved results still go.
		m = engine.Meta{}
	}
	now := a.now()
	if a.cache != nil {
		combos := append(engine.Combinations(m.Vars), a.varsOf(sc, m))
		for _, vals := range combos {
			for name, src := range m.Sources {
				r := src.Request(now, vals)
				for k, v := range m.SourceHeaders[name] {
					r.Headers[k] = engine.ExpandVars(v, now, vals)
				}
				if err := a.cache.Forget(r.CacheKey()); err != nil {
					return err
				}
				if r.URL != r.CacheKey() {
					_ = a.cache.Forget(r.URL)
				}
			}
		}
		if err := a.cache.ForgetOwner(sc.ID); err != nil {
			return err
		}
	}
	for _, id := range m.Feeds {
		if err := a.samples.Reset(id); err != nil {
			return err
		}
	}
	if m.NetProbe != nil {
		a.forgetNetProbe()
	}
	a.invalidate(sc.ID)
	a.invalidate(draftKey)
	a.forced[sc.ID] = true
	return nil
}

// resetButton forgets a script's data, as a button. The first click asks for a
// second one, as deleting does, since what is forgotten is read again.
func (a *app) resetButton(sc store.Script) {
	label := tr("重置数据")
	if a.confirmReset == sc.ID {
		label = tr("确认重置")
	}
	btn(label).OnClick(func() {
		a.clickReset(sc)
	})
}

// resetIcon is resetButton as an icon, for a phone.
func (a *app) resetIcon(sc store.Script) {
	actionIcon(icon("rotate-ccw"), tr("重置数据"), a.confirmReset == sc.ID).OnClick(func() {
		a.clickReset(sc)
	})
}

// clickReset resets on the second click, and says so on the first.
func (a *app) clickReset(sc store.Script) {
	if a.confirmReset != sc.ID {
		a.confirmReset = sc.ID
		a.status = tr("再点一次「确认重置」才会清空这个脚本的数据")
		a.bump()
		return
	}
	a.confirmReset = ""
	if err := a.resetData(sc); err != nil {
		a.status = tr("重置失败：") + err.Error()
		a.bump()
		return
	}
	a.status = tr("已重置，下次打开会重新取数")
	a.bump()
}
