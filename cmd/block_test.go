package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fjbalsamo/storyline/internal/backlog"
)

func TestAC_1_1_AC_1_5_BlockInProgress(t *testing.T) {
	_, path, root := project(t, backlog.StatusInProgress, "- [ ] 1. (AC-1.1) Manual test\n")
	taskPath := filepath.Join(root, "storyline/active/US-001-x/tasks.md")
	before, err := os.ReadFile(taskPath)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	rootCmd.SetOut(&out)
	rootCmd.SetErr(&out)
	rootCmd.SetArgs([]string{"block", "US-001", "--reason", "Awaiting credentials", "--backlog", path})
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("block: %v", err)
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), "status: blocked") || !strings.Contains(string(raw), "blocked_reason: Awaiting credentials") || !strings.Contains(string(raw), "blocked_date: \""+time.Now().Format("2006-01-02")+"\"") {
		t.Fatalf("backlog missing blocking data: %s", raw)
	}
	if _, err := runValidate(t, path); err != nil {
		t.Fatalf("validate: %v", err)
	}
	after, err := os.ReadFile(taskPath)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("tasks changed: %v", err)
	}
}

func TestAC_1_1_BlockRejectsWithoutSaving(t *testing.T) {
	for _, tc := range []struct {
		name   string
		status backlog.Status
		args   []string
	}{
		{"missing reason", backlog.StatusInProgress, nil},
		{"empty reason", backlog.StatusInProgress, []string{"--reason", "  "}},
		{"wrong status", backlog.StatusReady, []string{"--reason", "credentials"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, path, _ := project(t, tc.status, "")
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			reasonFlag := blockCmd.Flags().Lookup("reason")
			_ = reasonFlag.Value.Set("")
			reasonFlag.Changed = false
			args := append([]string{"block", "US-001", "--backlog", path}, tc.args...)
			rootCmd.SetArgs(args)
			var out bytes.Buffer
			rootCmd.SetOut(&out)
			rootCmd.SetErr(&out)
			t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
			if err := rootCmd.Execute(); err == nil {
				t.Fatal("expected rejection")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("backlog changed: %v", err)
			}
		})
	}
}

func TestAC_1_5_ValidateBlockingMetadata(t *testing.T) {
	for _, tc := range []struct {
		name                string
		status              backlog.Status
		reason, date, story string
		valid               bool
	}{
		{"existing v1", backlog.StatusInProgress, "", "", "storyline/active/US-001-x/story.md", true},
		{"valid blocked", backlog.StatusBlocked, "credentials", "2026-12-21", "storyline/active/US-001-x/story.md", true},
		{"missing reason", backlog.StatusBlocked, "", "2026-12-21", "storyline/active/US-001-x/story.md", false},
		{"blank reason", backlog.StatusBlocked, "   ", "2026-12-21", "storyline/active/US-001-x/story.md", false},
		{"missing date", backlog.StatusBlocked, "credentials", "", "storyline/active/US-001-x/story.md", false},
		{"invalid date", backlog.StatusBlocked, "credentials", "2026-02-30", "storyline/active/US-001-x/story.md", false},
		{"missing story", backlog.StatusBlocked, "credentials", "2026-12-21", "", false},
		{"reason on unblocked", backlog.StatusInProgress, "credentials", "", "storyline/active/US-001-x/story.md", false},
		{"date on unblocked", backlog.StatusInProgress, "", "2026-12-21", "storyline/active/US-001-x/story.md", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var reason, date *string
			if tc.reason != "" {
				reason = &tc.reason
			}
			if tc.date != "" {
				date = &tc.date
			}
			b := &backlog.Backlog{Version: 1, Items: []backlog.Item{{ID: "US-001", As: "a", Want: "b", SoThat: "c", Status: tc.status, Story: tc.story, BlockedReason: reason, BlockedDate: date}}}
			if err := b.Validate(); (err == nil) != tc.valid {
				t.Fatalf("Validate() = %v, valid = %v", err, tc.valid)
			}
		})
	}
}
