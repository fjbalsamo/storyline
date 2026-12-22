package cmd

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"

	"github.com/fjbalsamo/storyline/internal/backlog"
)

func TestAC_1_2_ListMarksNextUnblockedStory(t *testing.T) {
	b := &backlog.Backlog{Items: []backlog.Item{{ID: "US-001", Status: backlog.StatusBlocked}, {ID: "US-002", Status: backlog.StatusTodo}}}
	rows, next := listRows(b, listFilter{})
	var output bytes.Buffer
	if err := printList(&output, rows, next); err != nil {
		t.Fatal(err)
	}
	if len(rows) != 2 || next != 1 || !strings.Contains(output.String(), "▶  US-002") {
		t.Fatalf("rows=%+v next=%d output=%q", rows, next, output.String())
	}
	b.Items = b.Items[:1]
	rows, next = listRows(b, listFilter{})
	if len(rows) != 1 || next != -1 {
		t.Fatalf("blocked-only: rows=%+v next=%d", rows, next)
	}
}

func TestAC_2_1_ListShowsBlockedSeparately(t *testing.T) {
	b := backlog.New()
	reason, date := "Waiting for credentials", "2026-12-21"
	b.Items = []backlog.Item{
		{ID: "US-001", As: "a", Want: "blocked work", SoThat: "c", Status: backlog.StatusBlocked, Story: "storyline/active/US-001-x/story.md", BlockedReason: &reason, BlockedDate: &date},
		{ID: "US-002", As: "a", Want: "available work", SoThat: "c", Status: backlog.StatusTodo},
	}
	path := filepath.Join(t.TempDir(), "storyline", "backlog.yaml")
	if err := b.Save(path); err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	rootCmd.SetOut(&output)
	rootCmd.SetErr(&output)
	rootCmd.SetArgs([]string{"list", "--backlog", path})
	t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })
	if err := rootCmd.Execute(); err != nil {
		t.Fatal(err)
	}
	got := output.String()
	parts := strings.Split(got, "Blocked stories:")
	if len(parts) != 2 || strings.Contains(parts[0], "US-001") || !strings.Contains(parts[0], "US-002") || strings.Count(got, "US-001") != 1 {
		t.Fatalf("incorrect sections: %q", got)
	}
	for _, want := range []string{"US-001", reason, date} {
		if !strings.Contains(parts[1], want) {
			t.Errorf("blocked section missing %q: %s", want, parts[1])
		}
	}
}

func TestAC_2_1_ListBlockedFiltersAndStory(t *testing.T) {
	reason, date := "waiting", "2026-12-21"
	b := &backlog.Backlog{Items: []backlog.Item{
		{ID: "US-001", As: "a player", Want: "access", Ref: "TKT-1", Status: backlog.StatusBlocked, BlockedReason: &reason, BlockedDate: &date},
		{ID: "US-002", As: "a user", Want: "continue", Ref: "TKT-1", Status: backlog.StatusTodo},
		{ID: "US-003", As: "a user", Want: "finish", Ref: "TKT-2", Status: backlog.StatusDone},
		{ID: "US-004", As: "a user", Want: "resume", Ref: "TKT-2", Status: backlog.StatusBlocked, BlockedReason: &reason, BlockedDate: &date},
	}}
	for _, tc := range []struct {
		name         string
		filter       listFilter
		want, absent []string
	}{
		{"default", listFilter{}, []string{"▶  US-002", "Blocked stories:", "US-001", "US-004", "As a player, I want access"}, []string{"US-003"}},
		{"blocked", listFilter{status: backlog.StatusBlocked, statusSet: true}, []string{"Blocked stories:", "US-001", "US-004", "As a player, I want access"}, []string{"US-002", "US-003", "▶"}},
		{"todo", listFilter{status: backlog.StatusTodo, statusSet: true}, []string{"▶  US-002"}, []string{"Blocked stories:", "US-001", "US-004"}},
		{"ref", listFilter{ref: "TKT-1"}, []string{"US-001", "US-002", "Blocked stories:"}, []string{"US-003", "US-004"}},
		{"ref no blocked", listFilter{ref: "missing"}, []string{"No stories to show."}, []string{"Blocked stories:"}},
		{"all", listFilter{all: true}, []string{"US-001", "US-002", "US-003", "US-004", "Blocked stories:"}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rows, next := listRows(b, tc.filter)
			var out bytes.Buffer
			if err := printList(&out, rows, next); err != nil {
				t.Fatal(err)
			}
			for _, want := range tc.want {
				if !strings.Contains(out.String(), want) {
					t.Errorf("missing %q: %s", want, out.String())
				}
			}
			for _, absent := range tc.absent {
				if strings.Contains(out.String(), absent) {
					t.Errorf("unexpected %q: %s", absent, out.String())
				}
			}
			if strings.Contains(out.String(), "US-001") && strings.Contains(out.String(), "US-004") && strings.Index(out.String(), "US-001") > strings.Index(out.String(), "US-004") {
				t.Error("blocked order changed")
			}
		})
	}
}
