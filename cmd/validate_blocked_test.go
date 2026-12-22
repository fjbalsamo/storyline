package cmd

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/fjbalsamo/storyline/internal/backlog"
)

func TestAC_2_2_ValidateBlockedWarnings(t *testing.T) {
	b, path, root := project(t, backlog.StatusInProgress, "")
	reason1, date1 := "credentials", "2026-03-07"
	reason2, date2 := "network", "2026-03-08"
	b.Items[0].Status, b.Items[0].BlockedReason, b.Items[0].BlockedDate = backlog.StatusBlocked, &reason1, &date1
	storyPath := "storyline/active/US-002-x/story.md"
	if err := os.MkdirAll(filepath.Join(root, filepath.Dir(storyPath)), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, storyPath), []byte("# US-002: T\n\n### AC-2.1: a\n- Given x\n- When y\n- Then z\n"), 0644); err != nil {
		t.Fatal(err)
	}
	b.Items = append(b.Items, backlog.Item{ID: "US-002", As: "a", Want: "b", SoThat: "c", Status: backlog.StatusBlocked, Story: storyPath, BlockedReason: &reason2, BlockedDate: &date2})
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	location, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := func() time.Time { return time.Date(2026, 3, 9, 0, 5, 0, 0, location) }
	var stdout, stderr bytes.Buffer
	if err := validateWithClock(path, &stdout, &stderr, now); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("✓ %s is valid (2 stories)\n", path); stdout.String() != want {
		t.Fatalf("stdout = %q, want %q", stdout.String(), want)
	}
	for _, want := range []string{"US-001", "credentials", "2 days", "US-002", "network", "1 day"} {
		if !strings.Contains(stderr.String(), want) {
			t.Errorf("stderr missing %q: %s", want, stderr.String())
		}
	}
	if strings.Contains(stderr.String(), "1 days") {
		t.Fatalf("singular day is incorrect: %s", stderr.String())
	}
	if strings.Count(stderr.String(), "warning:") != 2 {
		t.Fatalf("warnings: %q", stderr.String())
	}

	b.Items[0].BlockedDate = nil
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	stdout.Reset()
	stderr.Reset()
	if err := validateWithClock(path, &stdout, &stderr, now); err == nil {
		t.Fatal("invalid backlog accepted")
	}
	if stdout.Len() != 0 || stderr.Len() != 0 {
		t.Fatalf("invalid backlog wrote success or warnings: stdout %q stderr %q", stdout.String(), stderr.String())
	}
}

func TestAC_2_2_ValidateCommandSeparatesStreams(t *testing.T) {
	b, path, _ := project(t, backlog.StatusInProgress, "")
	reason, date := "credentials", "2026-03-07"
	b.Items[0].Status, b.Items[0].BlockedReason, b.Items[0].BlockedDate = backlog.StatusBlocked, &reason, &date
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	var stdout, stderr bytes.Buffer
	rootCmd.SetOut(&stdout)
	rootCmd.SetErr(&stderr)
	rootCmd.SetArgs([]string{"validate", "--backlog", path})
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	if want := fmt.Sprintf("✓ %s is valid (1 story)\n", path); stdout.String() != want {
		t.Errorf("stdout = %q, want %q", stdout.String(), want)
	}
	if !strings.Contains(stderr.String(), "warning: US-001") || !strings.Contains(stderr.String(), reason) {
		t.Errorf("stderr = %q", stderr.String())
	}
}

func TestAC_2_4_ValidateBlockedStoryLocation(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		valid      bool
	}{
		{"active", "storyline/active/US-001-x/story.md", true},
		{"outside active", "storyline/done/US-001-x/story.md", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b, path, root := project(t, backlog.StatusInProgress, "")
			reason, date := "credentials", "2026-12-21"
			b.Items[0].Status, b.Items[0].BlockedReason, b.Items[0].BlockedDate, b.Items[0].Story = backlog.StatusBlocked, &reason, &date, tc.path
			if err := os.MkdirAll(filepath.Dir(filepath.Join(root, tc.path)), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(filepath.Join(root, tc.path), []byte(storyMD), 0644); err != nil {
				t.Fatal(err)
			}
			if err := b.Save(path); err != nil {
				t.Fatal(err)
			}
			var stdout, stderr bytes.Buffer
			err := validateWithClock(path, &stdout, &stderr, fixedClock)
			if tc.valid && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if !tc.valid && (err == nil || !strings.Contains(err.Error(), "US-001") || !strings.Contains(err.Error(), "requires the story under storyline/active/")) {
				t.Fatalf("expected location error, got %v", err)
			}
		})
	}
}
