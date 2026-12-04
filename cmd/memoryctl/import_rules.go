package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// classificationRules decide what each imported handoff section becomes.
//
// Section rules are matched against the section heading; the first match sets
// the item type, status and tags. Sections that match nothing become notes.
// Content rules are matched against the heading and body; every match adds its
// tags, and the first match that names an area or platform sets it.
// A match is case-insensitive and must start at a word boundary, so "decision"
// matches "Decisions" but "done" does not match "abandoned".
type classificationRules struct {
	Sections []sectionRule `json:"sections"`
	Content  []contentRule `json:"content"`
}

type sectionRule struct {
	Match  []string `json:"match"`
	Type   string   `json:"type"`
	Status string   `json:"status"`
	Tags   []string `json:"tags,omitempty"`
}

type contentRule struct {
	Match    []string `json:"match"`
	Tags     []string `json:"tags,omitempty"`
	Area     string   `json:"area,omitempty"`
	Platform string   `json:"platform,omitempty"`
}

// Values allowed by the CHECK constraints in schema/schema.sql.
var (
	allowedItemTypes = []string{"checkpoint", "decision", "task", "issue", "blocker", "verification", "state_snapshot", "artifact", "feature", "note"}
	allowedStatuses  = []string{"open", "active", "blocked", "watching", "proposed", "resolved", "verified", "superseded", "archived"}
)

func defaultClassificationRules() classificationRules {
	return classificationRules{
		Sections: []sectionRule{
			{Match: []string{"decision"}, Type: "decision", Status: "verified", Tags: []string{"decision"}},
			{Match: []string{"blocker", "blocked"}, Type: "blocker", Status: "blocked", Tags: []string{"blocker"}},
			{Match: []string{"implemented", "done", "shipped", "completed"}, Type: "feature", Status: "verified", Tags: []string{"feature"}},
			{Match: []string{"to test", "test next", "to verify", "verification"}, Type: "verification", Status: "open", Tags: []string{"testing"}},
			{Match: []string{"next step", "todo", "to do", "follow-up", "follow up"}, Type: "task", Status: "proposed", Tags: []string{"next-step"}},
			{Match: []string{"current state", "current status", "status"}, Type: "state_snapshot", Status: "active", Tags: []string{"state"}},
		},
	}
}

func loadClassificationRules(path string) (classificationRules, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return classificationRules{}, fmt.Errorf("read rules file: %w", err)
	}
	var rules classificationRules
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&rules); err != nil {
		return classificationRules{}, fmt.Errorf("parse rules file %s: %w", path, err)
	}
	if err := rules.validate(); err != nil {
		return classificationRules{}, fmt.Errorf("rules file %s: %w", path, err)
	}
	return rules, nil
}

func (r classificationRules) validate() error {
	for i, rule := range r.Sections {
		if len(rule.Match) == 0 {
			return fmt.Errorf("sections[%d]: match must not be empty", i)
		}
		if !slices.Contains(allowedItemTypes, rule.Type) {
			return fmt.Errorf("sections[%d]: type %q is not one of %s", i, rule.Type, strings.Join(allowedItemTypes, ", "))
		}
		if !slices.Contains(allowedStatuses, rule.Status) {
			return fmt.Errorf("sections[%d]: status %q is not one of %s", i, rule.Status, strings.Join(allowedStatuses, ", "))
		}
	}
	for i, rule := range r.Content {
		if len(rule.Match) == 0 {
			return fmt.Errorf("content[%d]: match must not be empty", i)
		}
		if len(rule.Tags) == 0 && rule.Area == "" && rule.Platform == "" {
			return fmt.Errorf("content[%d]: needs at least one of tags, area, platform", i)
		}
	}
	return nil
}

func (r classificationRules) classify(section handoffSection) sectionClassification {
	heading := strings.ToLower(section.Title)
	combined := heading + "\n" + strings.ToLower(section.Body)
	classification := sectionClassification{ItemType: "note", Status: "active"}

	for _, rule := range r.Sections {
		if containsAny(heading, rule.Match) {
			classification.ItemType = rule.Type
			classification.Status = rule.Status
			classification.Tags = append(classification.Tags, rule.Tags...)
			break
		}
	}

	for _, rule := range r.Content {
		if !containsAny(combined, rule.Match) {
			continue
		}
		classification.Tags = append(classification.Tags, rule.Tags...)
		classification.Area = firstNonEmpty(classification.Area, rule.Area)
		classification.Platform = firstNonEmpty(classification.Platform, rule.Platform)
	}

	classification.Tags = dedupeStrings(classification.Tags)
	return classification
}

func containsAny(text string, needles []string) bool {
	for _, needle := range needles {
		needle = strings.ToLower(strings.TrimSpace(needle))
		if needle != "" && containsAtWordStart(text, needle) {
			return true
		}
	}
	return false
}

func containsAtWordStart(text string, needle string) bool {
	for offset := 0; offset <= len(text)-len(needle); {
		index := strings.Index(text[offset:], needle)
		if index < 0 {
			return false
		}
		index += offset
		if index == 0 {
			return true
		}
		previous, _ := utf8.DecodeLastRuneInString(text[:index])
		if !unicode.IsLetter(previous) && !unicode.IsDigit(previous) {
			return true
		}
		offset = index + 1
	}
	return false
}
