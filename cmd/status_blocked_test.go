package cmd

import (
	"bytes"
	"os"
	"strings"
	"testing"

	"github.com/fjbalsamo/storyline/internal/backlog"
)

func TestAC_1_4_StatusBlockedTransitions(t *testing.T) {
	for _, target := range []string{"todo", "refining", "ready", "in-progress", "blocked", "done"} {
		t.Run("blocked to "+target, func(t *testing.T) {
			b, path, _ := project(t, backlog.StatusInProgress, "")
			reason, date := "credentials", "2026-12-21"
			b.Items[0].Status, b.Items[0].BlockedReason, b.Items[0].BlockedDate = backlog.StatusBlocked, &reason, &date
			if err := b.Save(path); err != nil {
				t.Fatal(err)
			}
			before, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			var out bytes.Buffer
			rootCmd.SetOut(&out)
			rootCmd.SetErr(&out)
			rootCmd.SetArgs([]string{"status", "US-001", target, "--backlog", path})
			t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
			if err := rootCmd.Execute(); err == nil {
				t.Fatal("expected transition rejection")
			}
			after, err := os.ReadFile(path)
			if err != nil || !bytes.Equal(before, after) {
				t.Fatalf("backlog changed: %v", err)
			}
		})
	}
	t.Run("in-progress to blocked", func(t *testing.T) {
		_, path, _ := project(t, backlog.StatusInProgress, "")
		before, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetErr(&out)
		rootCmd.SetArgs([]string{"status", "US-001", "blocked", "--backlog", path})
		t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
		if err := rootCmd.Execute(); err == nil {
			t.Fatal("expected transition rejection")
		}
		after, err := os.ReadFile(path)
		if err != nil || !bytes.Equal(before, after) {
			t.Fatalf("backlog changed: %v", err)
		}
	})
	t.Run("discard and restore", func(t *testing.T) {
		b, path, _ := project(t, backlog.StatusInProgress, "")
		reason, date := "credentials", "2026-12-21"
		b.Items[0].Status, b.Items[0].BlockedReason, b.Items[0].BlockedDate = backlog.StatusBlocked, &reason, &date
		if err := b.Save(path); err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		rootCmd.SetOut(&out)
		rootCmd.SetErr(&out)
		t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
		for _, target := range []string{"discarded", "todo"} {
			rootCmd.SetArgs([]string{"status", "US-001", target, "--backlog", path})
			if err := rootCmd.Execute(); err != nil {
				t.Fatalf("status %s: %v", target, err)
			}
			raw, err := os.ReadFile(path)
			if err != nil {
				t.Fatal(err)
			}
			if strings.Contains(string(raw), "blocked_reason:") || strings.Contains(string(raw), "blocked_date:") {
				t.Fatalf("blocking metadata retained: %s", raw)
			}
			got, err := backlog.Load(path)
			if err != nil || got.Items[0].Status != backlog.Status(target) {
				t.Fatalf("unexpected status: %v, %v", got, err)
			}
		}
	})
}
