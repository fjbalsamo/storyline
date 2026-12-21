package cmd

import (
	"bytes"
	"os"
	"testing"

	"github.com/fjbalsamo/storyline/internal/backlog"
)

func TestAC_1_1_Unblock(t *testing.T) {
	b, path, root := project(t, backlog.StatusInProgress, "- [ ] 1. (AC-1.1) Verify manually\n")
	reason, date := "Waiting for credentials", "2026-12-21"
	b.Items[0].Status = backlog.StatusBlocked
	b.Items[0].BlockedReason, b.Items[0].BlockedDate = &reason, &date
	b.Items = append(b.Items, backlog.Item{ID: "US-002", As: "a", Want: "b", SoThat: "c", Status: backlog.StatusInProgress, Story: b.Items[0].Story})
	// The second story needs its own valid story file for whole-backlog validation.
	b.Items[1].Story = "storyline/active/US-002-x/story.md"
	if err := os.MkdirAll(root+"/storyline/active/US-002-x", 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(root+"/"+b.Items[1].Story, []byte("# US-002: T\n\n### AC-2.1: a\n- Given x\n- When y\n- Then z\n"), 0644); err != nil {
		t.Fatal(err)
	}
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	rootCmd.SetOut(&output)
	rootCmd.SetErr(&output)
	rootCmd.SetArgs([]string{"unblock", "US-001", "--backlog", path})
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	got, err := backlog.Load(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Items[0].Status != backlog.StatusInProgress || got.Items[0].BlockedReason != nil || got.Items[0].BlockedDate != nil {
		t.Fatalf("unblocked item: %+v", got.Items[0])
	}
	if got.Items[1].Status != backlog.StatusInProgress {
		t.Fatalf("other story changed: %+v", got.Items[1])
	}
	if err := validateAll(got, root); err != nil {
		t.Fatal(err)
	}
}

func TestAC_1_1_UnblockRejectsNonBlockedWithoutSaving(t *testing.T) {
	_, path, _ := project(t, backlog.StatusInProgress, "")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	rootCmd.SetOut(&output)
	rootCmd.SetErr(&output)
	rootCmd.SetArgs([]string{"unblock", "US-001", "--backlog", path})
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
	if err := rootCmd.Execute(); err == nil {
		t.Fatal("expected rejection")
	}
	after, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatalf("backlog changed: %v", err)
	}
}
