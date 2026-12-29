// Package boardhealth describes local observations. Only the bundled status
// provider receives a Snapshot. It contains no script inputs, logs or data.
package boardhealth

import (
	"encoding/json"
	"strings"
	"time"
)

// Report is an optional return value of render, shared by JS and BAR.
type Report struct {
	Status  string `json:"status"`
	Message string `json:"message,omitempty"`
}

func NewReport(status, message string) *Report {
	switch status {
	case "ok", "warn", "error":
		message = strings.Join(strings.Fields(message), " ")
		if r := []rune(message); len(r) > 80 {
			message = string(r[:79]) + "…"
		}
		return &Report{status, message}
	}
	return nil
}

// Ignore unrelated or malformed health fields in older scripts.
func (r *Report) UnmarshalJSON(b []byte) error {
	type fields Report
	var f fields
	if json.Unmarshal(b, &f) == nil {
		if v := NewReport(f.Status, f.Message); v != nil {
			*r = *v
		}
	}
	return nil
}

// Render measures a single JS invocation. Bytes allocated by a render
// are neither retained heap size nor the process's resident memory.
type Render struct {
	Retained  int64 `json:"retained,omitempty"`
	At        int64 `json:"at"`
	Micros    int64 `json:"micros"`
	Allocated int64 `json:"allocated"`
}

func Measure(start time.Time, bytes int64) Render {
	now := time.Now()
	return Render{At: now.UnixMilli(), Micros: now.Sub(start).Microseconds(), Allocated: max(0, bytes)}
}

type Component struct {
	Operation string  `json:"operation,omitempty"`
	ID        string  `json:"id"`
	Name      string  `json:"name"`
	Kind      string  `json:"kind"`
	State     string  `json:"state"`
	Report    *Report `json:"report,omitempty"`
	Render
}

type Sample struct {
	Time   int64  `json:"time"`
	Memory uint64 `json:"memory"`
	Heap   uint64 `json:"heap"`
}

type Snapshot struct {
	Version    string            `json:"version"`
	Platform   string            `json:"platform"`
	PID        int               `json:"pid"`
	Uptime     int64             `json:"uptime"`
	Goroutines int               `json:"goroutines"`
	Instances  int               `json:"instances"`
	Resident   bool              `json:"resident"`
	Storage    *int64            `json:"storage,omitempty"`
	Samples    []Sample          `json:"samples"`
	Services   map[string]string `json:"services"`
	Components []Component       `json:"components"`
}
