package main

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
)

// Numbers that move: a figure eases from its last value to a new one, the way
// a quote board's digits roll, and updates through a frame loop until it
// settles.

// tickDuration is how long a number takes to reach its new value.
const tickDuration = 350 * time.Millisecond

type tickState struct {
	from, to, shown float64
	start           time.Time
}

var ticks = map[string]*tickState{}

// clearScriptTicks removes animation states belonging to a deleted script.
func clearScriptTicks(id string) {
	delete(ticks, "card:"+id)
	delete(ticks, "hero:"+id)
}

// tickNumber returns the value currently shown for key moving toward v, and a
// signal that updates frame-by-frame until it settles (or nil if already at v).
func tickNumber(key string, v float64) (float64, *ui.Signal[float64]) {
	c := ui.Current()
	now := time.Now()
	if c != nil {
		now = c.Now()
	}
	st, ok := ticks[key]
	if !ok {
		ticks[key] = &tickState{from: v, to: v, shown: v, start: now}
		return v, nil
	}
	if st.to != v {
		st.from, st.to, st.start = st.shown, v, now
	}
	t := float64(now.Sub(st.start)) / float64(tickDuration)
	if t >= 1 {
		st.shown = v
		return v, nil
	}
	e := 1 - (1-t)*(1-t)*(1-t)
	st.shown = st.from + (st.to-st.from)*e
	if c == nil {
		return st.shown, nil
	}
	sig := ui.NewSignal(st.shown)
	ui.OnFrame(func(f ui.Frame) bool {
		tt := float64(f.Now.Sub(st.start)) / float64(tickDuration)
		if tt >= 1 {
			st.shown = st.to
			sig.Set(st.to)
			return false
		}
		if tt < 0 {
			tt = 0
		}
		ee := 1 - (1-tt)*(1-tt)*(1-tt)
		st.shown = st.from + (st.to-st.from)*ee
		sig.Set(st.shown)
		return true
	})
	return st.shown, sig
}

// numberText matches a figure at the start of a text, with what comes before
// it (such as "$") and after it (such as " kg") kept as they are.
var numberText = regexp.MustCompile(`^([^0-9+\-]*)([+-]?[0-9][0-9,]*(?:\.[0-9]+)?)(.*)$`)

// tickText animates the figure in text (the "65.3" of "65.3 kg") toward its
// value, with the same number of decimals. Returns a reactive text reader
// accepted directly by ui.Text.
func tickText(key, text string) func() string {
	m := numberText.FindStringSubmatch(text)
	if m == nil {
		return func() string { return text }
	}
	target, err := strconv.ParseFloat(strings.ReplaceAll(m[2], ",", ""), 64)
	if err != nil {
		return func() string { return text }
	}
	dec := 0
	if i := strings.IndexByte(m[2], '.'); i >= 0 {
		dec = len(m[2]) - i - 1
	}
	prefix, suffix := m[1], m[3]
	shown, sig := tickNumber(key, target)
	if sig == nil {
		out := prefix + strconv.FormatFloat(shown, 'f', dec, 64) + suffix
		return func() string { return out }
	}
	return func() string {
		return prefix + strconv.FormatFloat(sig.Get(), 'f', dec, 64) + suffix
	}
}
