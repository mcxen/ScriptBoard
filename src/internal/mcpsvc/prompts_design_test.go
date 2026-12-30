package mcpsvc

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestMCPPromptsCapabilityAndListGet(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}

	initRaw, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "initialize",
		"params":  map[string]any{},
	})
	var initResp struct {
		Result struct {
			Capabilities map[string]any `json:"capabilities"`
		} `json:"result"`
	}
	if err := json.Unmarshal(srv.Handle(initRaw), &initResp); err != nil {
		t.Fatal(err)
	}
	if _, ok := initResp.Result.Capabilities["prompts"]; !ok {
		t.Fatalf("expected prompts capability in initialize, got %#v", initResp.Result.Capabilities)
	}

	listRaw, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      2,
		"method":  "prompts/list",
	})
	var listResp struct {
		Result struct {
			Prompts []Prompt `json:"prompts"`
		} `json:"result"`
	}
	if err := json.Unmarshal(srv.Handle(listRaw), &listResp); err != nil {
		t.Fatal(err)
	}
	if len(listResp.Result.Prompts) < 3 {
		t.Fatalf("expected at least 3 prompts, got %d", len(listResp.Result.Prompts))
	}

	getRaw, _ := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      3,
		"method":  "prompts/get",
		"params": map[string]any{
			"name":      "clarify_widget_design",
			"arguments": map[string]string{"idea": "GitHub PR tracker"},
		},
	})
	var getResp struct {
		Result struct {
			Description string `json:"description"`
			Messages    []struct {
				Role    string `json:"role"`
				Content struct {
					Type string `json:"type"`
					Text string `json:"text"`
				} `json:"content"`
			} `json:"messages"`
		} `json:"result"`
	}
	if err := json.Unmarshal(srv.Handle(getRaw), &getResp); err != nil {
		t.Fatal(err)
	}
	if len(getResp.Result.Messages) != 1 || !strings.Contains(getResp.Result.Messages[0].Content.Text, "GitHub PR tracker") {
		t.Fatalf("unexpected prompts/get reply: %#v", getResp.Result)
	}
}

func TestBarDesignBriefToolClarifiesIntentAndMode(t *testing.T) {
	srv := Server{DataDir: t.TempDir()}

	out, err := srv.call("bar_design_brief", json.RawMessage(`{"idea":"split view PR inbox"}`))
	if err != nil {
		t.Fatal(err)
	}
	var brief struct {
		ClarifyingQuestionsNeeded bool             `json:"clarifyingQuestionsNeeded"`
		QuestionsForUser          []map[string]any `json:"questionsForUser"`
		RecommendedTemplates      []string         `json:"recommendedTemplates"`
		RecommendedFormat         string           `json:"recommendedFormat"`
	}
	if err := json.Unmarshal([]byte(out), &brief); err != nil {
		t.Fatal(err)
	}
	if !brief.ClarifyingQuestionsNeeded || len(brief.QuestionsForUser) != 3 {
		t.Fatalf("expected 3 clarifying questions for underspecified brief, got %#v", brief)
	}
	if len(brief.RecommendedTemplates) == 0 || brief.RecommendedTemplates[0] != "ops-feed" {
		t.Fatalf("expected ops-feed recommendation for split PR inbox, got %v", brief.RecommendedTemplates)
	}

	// Providing all dimensions satisfies clarification cleanly.
	fullOut, err := srv.call("bar_design_brief", json.RawMessage(`{"idea":"quota monitor","dataSource":"cookie_auth","surface":"menuBar","uiMode":"minimal"}`))
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal([]byte(fullOut), &brief); err != nil {
		t.Fatal(err)
	}
	if brief.ClarifyingQuestionsNeeded || len(brief.QuestionsForUser) != 0 {
		t.Fatalf("expected 0 remaining questions once clarified, got %#v", brief.QuestionsForUser)
	}
}
