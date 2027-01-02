package mcpsvc

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"math"
	"slices"
	"strconv"
	"strings"
	"time"

	"scriptboard/src/internal/bar"
	"scriptboard/src/internal/caps"
	"scriptboard/src/internal/engine"
	"scriptboard/src/internal/notify"
	"scriptboard/src/internal/store"
)

func notificationProblems(meta engine.Meta, result engine.Result) []string {
	if result.Notification == nil {
		return nil
	}
	if !slices.Contains(meta.Needs, caps.Notifications) {
		return []string{`notification requires needs: ["notifications"]`}
	}
	if err := result.Notification.Validate(); err != nil {
		return []string{err.Error()}
	}
	return nil
}

func (s Server) notifyComponent(ctx context.Context, args map[string]any) (string, bool, error) {
	if s.NotifyComponent == nil {
		return "", true, errors.New("component_notify requires the desktop app MCP server")
	}
	id, _ := args["id"].(string)
	if strings.TrimSpace(id) == "" {
		return "", true, errors.New("component id is required")
	}
	var msg notify.Message
	msg.ID, _ = args["notificationID"].(string)
	msg.Title, _ = args["title"].(string)
	msg.Body, _ = args["body"].(string)
	msg.Subtitle, _ = args["subtitle"].(string)
	msg.Silent, _ = args["silent"].(bool)
	if err := msg.Validate(); err != nil {
		return "", true, err
	}
	ctx, cancel := context.WithTimeout(ctx, time.Minute)
	defer cancel()
	if err := s.NotifyComponent(ctx, id, msg); err != nil {
		return "", true, err
	}
	return `{"submitted":true}`, true, nil
}

func (s Server) menubarAction(args map[string]any) (string, bool, error) {
	if s.LiveBar == nil {
		return "", true, errors.New("menubar_action requires the desktop app MCP server")
	}
	id, _ := args["id"].(string)
	inst, err := s.LiveBar(id)
	if err != nil {
		return "", true, err
	}
	action, snap, err := runBarAction(inst, args, true, time.Now().Add(10*time.Second))
	if err != nil {
		return "", true, err
	}
	if action.HostAction == bar.DesktopAction && s.MenuBarSnapshot != nil {
		live, ok := s.MenuBarSnapshot(id)
		pinned, known := live["desktopPinned"].(bool)
		if !ok || !known || inst.DesktopPinned() != pinned {
			return "", true, errors.New("desktop state changed; check desktop_widget_list before retrying")
		}
		inst.WaitIdle(250 * time.Millisecond)
		snap = inst.Snapshot()
		if snap.Retired() || snap.DesktopPinned != pinned {
			return "", true, errors.New("desktop control has not refreshed; check desktop_widget_list before retrying")
		}
	}
	payload := map[string]any{
		"id": id, "invoked": action, "actions": bar.CollectActions(snap), "panelTexts": bar.CollectTexts(snap.Panel),
		"card": snap.Card, "cardTexts": bar.CollectTexts(snap.Card),
		"tray": snap.Tray, "panel": snap.Panel, "detail": snap.Detail, "updatedAt": snap.UpdatedAt, "error": snap.Error,
	}
	if action.HostAction == bar.DesktopAction {
		payload["desktopPinned"] = snap.DesktopPinned
	}
	data, err := json.Marshal(payload)
	return string(data), true, err
}

func runBarAction(inst *bar.Instance, args map[string]any, live bool, deadline time.Time) (bar.ActionInfo, bar.Snapshot, error) {
	key, _ := args["key"].(string)
	id, _ := args["actionID"].(string)
	event, _ := args["event"].(string)
	snap := inst.Snapshot()
	var match bar.ActionInfo
	if (id == "") == (key == "") {
		return match, snap, errors.New("provide either key or actionID")
	}
	if live {
		stamp, _ := args["updatedAt"].(string)
		if (id != "" || stamp != "") && stamp != snap.UpdatedAt.Format(time.RFC3339Nano) {
			return match, snap, errors.New("missing or stale updatedAt; refresh menubar_show")
		}
	}
	for _, action := range bar.CollectActions(snap) {
		if (id != "" && action.ID != id) || (key != "" && action.Key != key) || (event != "" && action.Event != event) {
			continue
		}
		if match.ID != "" && match.ID != action.ID {
			return match, snap, errors.New("ambiguous action; supply a unique key and event or actionID")
		}
		match = action
	}
	if match.ID == "" {
		return match, snap, errors.New("no enabled action matches this snapshot")
	}
	arg := args["actionArg"]
	if err := match.ValidateArg(arg); err != nil {
		return match, snap, err
	}
	wait := time.Until(deadline)
	if wait <= 0 {
		return match, snap, context.DeadlineExceeded
	}
	// Live menubar actions use the snapshot stamp for optimistic concurrency.
	// MCP sandbox steps run sequentially on a fresh instance and background
	// scheduled/resource renders may legitimately bump UpdatedAt between the
	// snapshot and loop dispatch, so do not treat that as stale there.
	updatedAt := snap.UpdatedAt
	if !live {
		updatedAt = time.Time{}
	}
	next, ok := inst.InvokeActionAt(match.ID, arg, updatedAt, wait)
	if !ok {
		return match, next, errors.New("action expired or timed out; check state before retrying")
	}
	return match, next, nil
}

func (s Server) setBarInputs(args map[string]any) (string, bool, error) {
	id, _ := args["id"].(string)
	fields, _ := args["inputs"].(map[string]any)
	if len(fields) == 0 {
		return "", true, errors.New("provide inputs to update")
	}
	st, err := store.Open(s.DataDir)
	if err != nil {
		return "", true, err
	}
	sc, ok := st.Script(id)
	if !ok || !sc.IsBar() {
		return "", true, fmt.Errorf("unknown .bar component %q", id)
	}
	sp, err := bar.Parse(sc.Source)
	if err != nil {
		return "", true, err
	}
	set := st.Settings()
	if err := applyBarInputs(&set, id, sp, fields); err != nil {
		return "", true, err
	}
	if err := st.SetSettings(set); err != nil {
		return "", true, err
	}
	s.notifyChange()
	data, err := json.Marshal(bar.MaskInputs(sp, bar.MergeInputs(sp, set.ParamsFor(id))))
	return string(data), true, err
}

func applyBarInputs(set *store.Settings, id string, sp bar.Spec, fields map[string]any) error {
	cfgScript := store.Script{ID: id, Kind: store.KindBar}
	for name, raw := range fields {
		pos := slices.IndexFunc(sp.Inputs, func(input bar.InputSpec) bool { return input.Name == name })
		if pos < 0 {
			return fmt.Errorf("undeclared input %q", name)
		}
		field := sp.Inputs[pos]
		value, valid := raw.(string)
		switch field.Type {
		case "number":
			value = fmt.Sprint(raw)
			num, parseErr := strconv.ParseFloat(value, 64)
			valid = parseErr == nil && !math.IsNaN(num) && !math.IsInf(num, 0)
		case "boolean":
			value = fmt.Sprint(raw)
			valid = value == "true" || value == "false"
		case "select":
			valid = valid && slices.ContainsFunc(field.Options, func(option bar.InputOption) bool { return option.Value == value })
		}
		if !valid || (field.Required && strings.TrimSpace(value) == "") {
			return fmt.Errorf("invalid %s input %q", field.Type, name)
		}
		set.SetParam(cfgScript, name, value)
	}
	return nil
}
