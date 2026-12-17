package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"path"
	"strings"
)

const updateManifestSizeLimit = 1 << 20

type localizedUpdateTransport struct {
	http.RoundTripper
}

func (transport localizedUpdateTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	response, err := transport.RoundTripper.RoundTrip(request)
	if err != nil || response.StatusCode != http.StatusOK {
		return response, err
	}
	original := request
	for original.Response != nil && original.Response.Request != nil {
		original = original.Response.Request
	}
	url := strings.TrimPrefix(original.URL.String(), updateMirror)
	name := path.Base(original.URL.Path)
	if !strings.HasPrefix(url, "https://github.com/"+updateRepo+"/releases/") || !strings.HasPrefix(name, "update-") || !strings.HasSuffix(name, ".json") {
		return response, nil
	}
	defer response.Body.Close()
	raw, err := io.ReadAll(io.LimitReader(response.Body, updateManifestSizeLimit+1))
	if err != nil {
		return nil, err
	}
	if len(raw) > updateManifestSizeLimit {
		return nil, fmt.Errorf("update manifest exceeds %d bytes", updateManifestSizeLimit)
	}
	var manifest map[string]json.RawMessage
	if err := json.Unmarshal(raw, &manifest); err != nil {
		return nil, fmt.Errorf("invalid update manifest: %w", err)
	}
	if encoded, ok := manifest["notes"]; ok {
		var notes string
		if json.Unmarshal(encoded, &notes) == nil {
			manifest["notes"], _ = json.Marshal(selectLocalizedReleaseNotes(notes, curLang()))
		}
	}
	localized, err := json.Marshal(manifest)
	if err != nil {
		return nil, err
	}
	response.Body = io.NopCloser(bytes.NewReader(localized))
	response.ContentLength = int64(len(localized))
	response.Header.Del("Content-Length")
	return response, nil
}

func selectLocalizedReleaseNotes(notes, language string) string {
	if strings.TrimSpace(notes) == "" {
		return notes
	}
	wanted := releaseNotesLanguage(language)
	type section struct {
		language string
		lines    []string
	}
	var sections []section
	current := -1
	for _, line := range strings.Split(strings.ReplaceAll(notes, "\r\n", "\n"), "\n") {
		if current >= 0 && strings.HasPrefix(line, "## ") {
			break
		}
		if sectionLanguage := releaseNotesHeadingLanguage(line); sectionLanguage != "" {
			sections = append(sections, section{language: sectionLanguage})
			current = len(sections) - 1
			continue
		}
		if current >= 0 {
			sections[current].lines = append(sections[current].lines, line)
		}
	}
	if len(sections) == 0 {
		return strings.TrimSpace(notes)
	}
	for _, language := range []string{wanted, "en", ""} {
		for _, candidate := range sections {
			if candidate.language == language || language == "" {
				if text := strings.TrimSpace(strings.Join(candidate.lines, "\n")); text != "" {
					return text
				}
			}
		}
	}
	return ""
}

func releaseNotesLanguage(language string) string {
	tag := strings.ToLower(strings.TrimSpace(language))
	if strings.HasPrefix(tag, "zh") {
		return "zh"
	}
	if strings.HasPrefix(tag, "ja") {
		return "ja"
	}
	if strings.HasPrefix(tag, "ru") {
		return "ru"
	}
	return "en"
}

func releaseNotesHeadingLanguage(line string) string {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "### ") {
		return ""
	}
	title := strings.TrimSpace(strings.TrimPrefix(line, "### "))
	switch strings.ToLower(title) {
	case "简体中文", "中文", "zh", "zh-hans", "zh-cn":
		return "zh"
	case "日本語", "日文", "japanese", "ja":
		return "ja"
	case "русский", "russian", "ru":
		return "ru"
	case "english", "英文", "en":
		return "en"
	default:
		return ""
	}
}
