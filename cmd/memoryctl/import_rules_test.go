package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestDefaultRulesClassifyByHeading(t *testing.T) {
	rules := defaultClassificationRules()
	cases := []struct {
		title    string
		itemType string
		status   string
	}{
		{"Decisions", "decision", "verified"},
		{"Open blockers", "blocker", "blocked"},
		{"What is done", "feature", "verified"},
		{"Abandoned approaches", "note", "active"},
		{"Next steps", "task", "proposed"},
		{"To test next", "verification", "open"},
		{"Current state", "state_snapshot", "active"},
		{"Background", "note", "active"},
	}
	for _, tc := range cases {
		got := rules.classify(handoffSection{Title: tc.title})
		if got.ItemType != tc.itemType || got.Status != tc.status {
			t.Errorf("%q: got %s/%s, want %s/%s", tc.title, got.ItemType, got.Status, tc.itemType, tc.status)
		}
	}
}

func TestDefaultRulesAddNoContentTags(t *testing.T) {
	got := defaultClassificationRules().classify(handoffSection{Title: "Notes", Body: "redis cache login timeout"})
	if got.Platform != "" || got.Area != "" || len(got.Tags) != 0 {
		t.Fatalf("default rules should not infer platform/area/tags from content, got %+v", got)
	}
}

func TestContentRules(t *testing.T) {
	rules := classificationRules{Content: []contentRule{
		{Match: []string{"redis"}, Tags: []string{"redis"}, Area: "caching"},
		{Match: []string{"postgres"}, Tags: []string{"postgres"}, Area: "storage"},
		{Match: []string{"ios"}, Platform: "ios"},
	}}
	got := rules.classify(handoffSection{Title: "Findings", Body: "Redis and Postgres both slow; studios unaffected"})
	if got.Area != "caching" {
		t.Errorf("area: got %q, want first match %q", got.Area, "caching")
	}
	if !slices.Equal(got.Tags, []string{"redis", "postgres"}) {
		t.Errorf("tags: got %v", got.Tags)
	}
	if got.Platform != "" {
		t.Errorf("platform: %q should not match inside \"studios\"", got.Platform)
	}
}

func TestLoadClassificationRules(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}

	good := write("good.json", `{"sections":[{"match":["risk"],"type":"issue","status":"watching"}],"content":[{"match":["auth"],"tags":["auth"]}]}`)
	rules, err := loadClassificationRules(good)
	if err != nil {
		t.Fatal(err)
	}
	if got := rules.classify(handoffSection{Title: "Risks"}); got.ItemType != "issue" {
		t.Errorf("got %s, want issue", got.ItemType)
	}

	for name, content := range map[string]string{
		"bad-type.json":   `{"sections":[{"match":["x"],"type":"epic","status":"open"}]}`,
		"bad-status.json": `{"sections":[{"match":["x"],"type":"task","status":"wip"}]}`,
		"no-match.json":   `{"sections":[{"match":[],"type":"task","status":"open"}]}`,
		"empty-rule.json": `{"content":[{"match":["x"]}]}`,
		"unknown.json":    `{"section":[]}`,
	} {
		if _, err := loadClassificationRules(write(name, content)); err == nil {
			t.Errorf("%s: expected an error", name)
		} else if !strings.Contains(err.Error(), name) {
			t.Errorf("%s: error should name the file: %v", name, err)
		}
	}
}
