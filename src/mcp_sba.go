package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"scriptboard/src/internal/mcpsvc"
	"scriptboard/src/internal/store"
)

type appSBAHost struct{ a *app }

func sbaInstalled(sc store.Script) mcpsvc.SBAInstalled {
	return mcpsvc.SBAInstalled{ID: sc.CommunityID, ComponentID: sc.ID, Version: sc.CommunityVersion, HasPrevious: sc.SBAPrevious != ""}
}

// Run on the UI thread because import updates both the live component registry
// and community cache. An expired request cannot start a pending import.
func sbaHostCall[T any](ctx context.Context, a *app, fn func() (T, error)) (T, error) {
	type result struct {
		value T
		err   error
	}
	ch := make(chan result, 1)
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	a.postQuiet(func() {
		if err := ctx.Err(); err != nil {
			ch <- result{err: err}
			return
		}
		v, err := fn()
		ch <- result{v, err}
	})
	select {
	case r := <-ch:
		return r.value, r.err
	case <-ctx.Done():
		var zero T
		return zero, ctx.Err()
	}
}
func (h appSBAHost) InstallSBA(ctx context.Context, raw []byte, id string) (mcpsvc.SBAInstalled, error) {
	return sbaHostCall(ctx, h.a, func() (mcpsvc.SBAInstalled, error) {
		if h.a.store.Settings().MCP.ReadOnly {
			return mcpsvc.SBAInstalled{}, errors.New("MCP server is read-only")
		}
		if err := h.a.importWidgetZipBytes(raw); err != nil {
			return mcpsvc.SBAInstalled{}, err
		}
		sc, ok := h.a.installedCommunityScript(id)
		if !ok || sc.SBAPackage == "" {
			return mcpsvc.SBAInstalled{}, fmt.Errorf("installed SBA package %q not found", id)
		}
		return sbaInstalled(sc), nil
	})
}
func (h appSBAHost) ListSBA(ctx context.Context) ([]mcpsvc.SBAInstalled, error) {
	return sbaHostCall(ctx, h.a, func() ([]mcpsvc.SBAInstalled, error) {
		list := []mcpsvc.SBAInstalled{}
		for _, sc := range h.a.store.Scripts() {
			// ExportSBA resolves user installations by their community ID.
			// Bundled providers have no such ID and may coexist with a copy.
			if sc.SBAPackage != "" && sc.CommunityID != "" {
				list = append(list, sbaInstalled(sc))
			}
		}
		return list, nil
	})
}
func (h appSBAHost) ExportSBA(ctx context.Context, id string, previous bool) ([]byte, error) {
	return sbaHostCall(ctx, h.a, func() ([]byte, error) {
		sc, ok := h.a.installedCommunityScript(id)
		if !ok || sc.SBAPackage == "" {
			return nil, fmt.Errorf("no installed SBA package %q", id)
		}
		ref := sc.SBAPackage
		if previous {
			ref = sc.SBAPrevious
		}
		if ref == "" {
			return nil, errors.New("no previous authored SBA archive")
		}
		return h.a.sbaArchive(ref)
	})
}
