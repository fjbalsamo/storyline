package adapters

import (
	"os"
	"strings"
	"testing"
)

func TestAC_3_3_DocumentsSayWhatTraceReports(t *testing.T) {
	files, err := agentsMD{}.Render(nil)
	if err != nil {
		t.Fatal(err)
	}
	readme, err := os.ReadFile("../../README.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, doc := range []struct {
		name, content string
		want          []string
	}{
		{"AGENTS.md", string(files[0].Content), []string{
			"check which tests reference each acceptance criterion with `storyline trace <id>`",
		}},
		{"README.md", string(readme), []string{
			"1/2 criteria have tests (trace does not run them)",
			"is reported as having no tests",
			"**What ✓ means:** the criterion has at least one test that references it. `trace` does not run the tests",
			"Show which tests reference each acceptance criterion.",
		}},
	} {
		for _, want := range doc.want {
			if !strings.Contains(doc.content, want) {
				t.Errorf("%s missing %q", doc.name, want)
			}
		}
		for _, old := range []string{"tests prove each", "criteria covered", "reported as uncovered"} {
			if strings.Contains(doc.content, old) {
				t.Errorf("%s still says %q", doc.name, old)
			}
		}
	}
}
