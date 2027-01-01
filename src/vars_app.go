package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"slices"
	"strings"

	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/store"
)

// varsOf is the value of each of the script's variables: the user's choice, or
// the script's default.
func (a *app) varsOf(sc store.Script, m engine.Meta) map[string]string {
	return engine.ResolveVars(m.Vars, a.runtimeParams(sc.ID))
}

// metaWithDynamicOptions fills Var.Options from fetched source bodies for vars
// declaring optionsFrom (e.g. home list or device list -> selectable options).
func (a *app) metaWithDynamicOptions(sc store.Script, m engine.Meta) engine.Meta {
	cached, ok := a.dynamicOptions.Load(sc.ID)
	if !ok {
		return m
	}
	options := cached.(map[string][]engine.VarOption)
	m.Vars = slices.Clone(m.Vars)
	for index, field := range m.Vars {
		if values, found := options[field.Key]; found && field.OptionsFrom != nil {
			m.Vars[index].Options = values
		}
	}
	return m
}

func dynamicVarOptions(fields []engine.Var, bodies map[string]json.RawMessage) map[string][]engine.VarOption {
	var options map[string][]engine.VarOption
	for _, v := range fields {
		of := v.OptionsFrom
		if of == nil || of.Source == "" {
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(bodies[of.Source]))
		decoder.UseNumber()
		var root any
		if decoder.Decode(&root) != nil {
			continue
		}
		items := unwrapDynamicList(root)
		if items == nil {
			continue
		}
		merged := slices.Clone(v.Options)
		seen := map[string]bool{}
		for _, o := range v.Options {
			seen[o.Value] = true
		}
		vField := firstNonEmpty(of.Value, "id")
		lField := firstNonEmpty(of.Label, "name")
		for _, it := range items {
			mv, ok := it.(map[string]any)
			if !ok || mv[vField] == nil {
				continue
			}
			val := strings.TrimSpace(fmt.Sprint(mv[vField]))
			if val == "" || seen[val] {
				continue
			}
			lbl := val
			if lv, exists := mv[lField]; exists && lv != nil {
				lbl = strings.TrimSpace(fmt.Sprint(lv))
			}
			merged = append(merged, engine.VarOption{Value: val, Label: firstNonEmpty(lbl, val)})
			seen[val] = true
		}
		if options == nil {
			options = make(map[string][]engine.VarOption)
		}
		options[v.Key] = merged
	}
	return options
}

func unwrapDynamicList(root any) []any {
	switch v := root.(type) {
	case []any:
		return v
	case map[string]any:
		for _, k := range []string{"items", "list", "devices", "homes", "scenes", "values"} {
			if arr, ok := v[k].([]any); ok {
				return arr
			}
		}
	}
	return nil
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
	if a.writeComponentParam(sc, key, value, false) {
		a.syncMenuBar()
	}
}

func (a *app) toggleMultiValue(sc store.Script, key, value string) {
	meta, _ := a.metaOf(sc)
	selected := engine.MultiValues(a.varsOf(sc, meta)[key])
	if index := slices.Index(selected, value); index >= 0 {
		selected = slices.Delete(selected, index, index+1)
	} else {
		selected = append(selected, value)
	}
	a.setVar(sc, key, strings.Join(selected, ","))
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
	dm := a.metaWithDynamicOptions(sc, m)
	a.componentParameterForm(sc, scriptParamFields(dm), func() map[string]string { return engine.ResolveVars(dm.Vars, a.componentConfig(sc).Params) })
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
				r.ScriptID = sc.ID
				for k, v := range m.SourceHeaders[name] {
					r.Headers[k] = engine.ExpandVars(v, now, vals)
				}
				key := r.CacheKey()
				if err := a.cache.Forget(key); err != nil {
					return err
				}
				if r.URL != "" && r.URL != key {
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
