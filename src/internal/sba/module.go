package sba

import (
	"encoding/json"
	"errors"
	"strings"
)

// Module is the installed, executable form of a unified SBA. The host keeps
// metadata on one line so editing the body never changes the package identity.
// Only the original body goes into the archive's provider entry.
type Module struct {
	ID         string     `json:"id"`
	Name       string     `json:"name"`
	Version    string     `json:"version"`
	Definition Definition `json:"definition"`
}

const modulePrefix = "// @scriptboard/sba "

func IsModule(source string) bool { return strings.HasPrefix(source, modulePrefix) }

func (d Definition) Unified() bool { return d.Provider.Adapter == "" || d.Provider.Adapter == "sba" }

func (m Module) Source(body string) (string, error) {
	if err := m.validate(); err != nil {
		return "", err
	}
	header, err := json.Marshal(m)
	if err != nil {
		return "", err
	}
	return modulePrefix + string(header) + "\n" + body, nil
}

func ParseModule(source string) (Module, string, error) {
	var m Module
	line, body, ok := strings.Cut(source, "\n")
	if !ok || !IsModule(line) {
		return m, "", errors.New("missing SBA module header")
	}
	if err := json.Unmarshal([]byte(line[len(modulePrefix):]), &m); err != nil {
		return m, "", err
	}
	return m, body, m.validate()
}

func (m Module) validate() error {
	if !m.Definition.Unified() || !validKey(m.ID) || strings.ContainsAny(m.ID, "/\\?# ") || strings.Contains(m.ID, "..") || m.ID == "." || strings.TrimSpace(m.Name) == "" || strings.TrimSpace(m.Version) == "" {
		return errors.New("invalid SBA module identity")
	}
	return m.Definition.Validate()
}
