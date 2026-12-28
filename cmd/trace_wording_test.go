package cmd

import (
	"bytes"
	"strings"
	"testing"

	"github.com/fjbalsamo/storyline/internal/story"
	"github.com/fjbalsamo/storyline/internal/trace"
)

func TestAC_3_1_TraceCountSaysWhatItCounts(t *testing.T) {
	s := &story.Story{ID: "US-009", Title: "Count", Criteria: []story.Criterion{
		{ID: "AC-9.1", Name: "one"},
		{ID: "AC-9.2", Name: "two"},
		{ID: "AC-9.3", Name: "three"},
		{ID: "AC-9.4", Name: "four"},
	}}
	for _, tt := range []struct {
		name       string
		referenced int
		want       string
	}{
		{"all with tests", 4, "4/4 criteria have tests (trace does not run them)"},
		{"one without tests", 3, "3/4 criteria have tests (trace does not run them)"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			idx := trace.Index{}
			for _, c := range s.Criteria[:tt.referenced] {
				key, ok := trace.ParseCriterion(c.ID)
				if !ok {
					t.Fatalf("parse %s", c.ID)
				}
				idx[key] = []trace.Ref{{File: "x_test.go", Line: 1}}
			}
			var out bytes.Buffer
			uncovered := renderTrace(&out, s, idx)
			if uncovered != len(s.Criteria)-tt.referenced {
				t.Errorf("uncovered = %d", uncovered)
			}
			lines := strings.Split(strings.TrimRight(out.String(), "\n"), "\n")
			if last := lines[len(lines)-1]; last != tt.want {
				t.Errorf("last line = %q, want %q", last, tt.want)
			}
		})
	}
}

// Reads the command's fields instead of running --help: Cobra keeps the help
// flag set for the tests that run afterwards.
func TestAC_3_2_TraceHelpExplainsCheckMark(t *testing.T) {
	const wantShort = "Show which tests reference each acceptance criterion"
	if traceCmd.Short != wantShort {
		t.Errorf("Short = %q, want %q", traceCmd.Short, wantShort)
	}
	const want = "Trace does not run the tests: a ✓ means that a criterion has tests, " +
		"not that they pass or that the criterion is met."
	if long := strings.Join(strings.Fields(traceCmd.Long), " "); !strings.Contains(long, want) {
		t.Errorf("Long missing %q:\n%s", want, traceCmd.Long)
	}
}
