package notify

import (
	"errors"
	"strings"
	"unicode/utf8"
)

type Message struct {
	ID       string `json:"id,omitempty"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle,omitempty"`
	Body     string `json:"body,omitempty"`
	Silent   bool   `json:"silent,omitempty"`
}

func (msg Message) Validate() error {
	if strings.TrimSpace(msg.Title) == "" {
		return errors.New("notification title is required")
	}
	if utf8.RuneCountInString(msg.ID) > 64 || utf8.RuneCountInString(msg.Title) > 120 ||
		utf8.RuneCountInString(msg.Subtitle) > 160 || utf8.RuneCountInString(msg.Body) > 1024 ||
		strings.ContainsRune(msg.ID+msg.Title+msg.Subtitle+msg.Body, 0) {
		return errors.New("invalid notification: limit id/title/subtitle/body to 64/120/160/1024 characters and omit NUL")
	}
	return nil
}
