package cmd

import (
	"bytes"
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
