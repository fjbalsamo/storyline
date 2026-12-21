package templates

import (
	"strings"
	"testing"
)

func TestCommands(t *testing.T) {
	cmds, err := Commands()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"context", "add", "import", "refine", "slice", "apply", "block", "unblock", "verify", "done"}
	if len(cmds) != len(want) {
		t.Fatalf("got %d commands", len(cmds))
	}
	for i, c := range cmds {
		if c.Name != want[i] {
			t.Errorf("order[%d] = %s, want %s", i, c.Name, want[i])
		}
		if !strings.Contains(c.Body, ArgsPlaceholder) {
			t.Errorf("%s: body has no %s", c.Name, ArgsPlaceholder)
		}
		if strings.Contains(c.Body, "$ARGUMENTS") {
			t.Errorf("%s: tool-specific placeholder left", c.Name)
		}
	}
}

func TestParseMissingField(t *testing.T) {
	if _, err := parse("x", []byte("---\ndescription: d\n---\nbody")); err == nil {
		t.Error("expected error for missing argument_hint")
	}
}

// TestContextKeepsItsGuardrails stops future edits from dropping the rules
// that keep AGENTS.md short, durable and free of feature details.
func TestContextKeepsItsGuardrails(t *testing.T) {
	cmds, err := Commands()
	if err != nil {
		t.Fatal(err)
	}
	body := cmds[0].Body
	for _, want := range []string{
		"What must NOT go in",
		"next ten stories",
		"### Do",
		"### Don't",
		"under 60 lines",
		"storyline/living/",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("context body lost %q", want)
		}
	}
}

func commandBody(t *testing.T, name string) string {
	t.Helper()
	cmds, err := Commands()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cmds {
		if c.Name == name {
			return c.Body
		}
	}
	t.Fatalf("no command %q", name)
	return ""
}

func TestRelatedReposInRefineAndSlice(t *testing.T) {
	for _, name := range []string{"refine", "slice"} {
		body := commandBody(t, name)
		for _, want := range []string{
			"storyline/config.yaml",
			"dependsOn",
			"ready-to-paste `/story:add",
			"Don't wait for an answer",
			"External dependencies",
			"storyline config add-dependency",
		} {
			if !strings.Contains(body, want) {
				t.Errorf("%s lacks %q", name, want)
			}
		}
	}
	if !strings.Contains(commandBody(t, "slice"), "mock") {
		t.Error("slice does not plan a mock")
	}
}

func TestApplyUsesTheMock(t *testing.T) {
	body := commandBody(t, "apply")
	for _, want := range []string{"mock", "assumed contract", "Never block"} {
		if !strings.Contains(body, want) {
			t.Errorf("apply lacks %q", want)
		}
	}
}

func TestImportIsReadOnlyAndUsesRefs(t *testing.T) {
	body := commandBody(t, "import")
	for _, want := range []string{
		"Read only",
		"Never create, update, transition",
		"storyline list --ref",
		"more than 10",
		"storyline add --as",
		"--ref <KEY>",
		"Do not invent missing information",
		"needing refinement",
		"ask **once**",
	} {
		if !strings.Contains(body, want) {
			t.Errorf("import lacks %q", want)
		}
	}
}

func TestRefineReadsTheTicketFromRef(t *testing.T) {
	body := commandBody(t, "refine")
	for _, want := range []string{"`ref`", "read that ticket", "read-only", "never invent business rules"} {
		if !strings.Contains(body, want) {
			t.Errorf("refine lacks %q", want)
		}
	}
}

func TestTechnicalUncertaintyPrecedesWork(t *testing.T) {
	guidance, err := TechnicalUncertainty()
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"material technical uncertainties", "repository inspection or authoritative documentation",
		"does not block a meaningful next step", "smallest experiment", "expected evidence, scope, and stopping condition",
		"explicit user approval before experimenting", "without new user approval", "summarize the evidence",
		"which uncertainties remain", "whether the current step can resume", "hypothesis is disproved",
		"Do not invent facts or acceptance criteria",
	} {
		if !strings.Contains(guidance, want) {
			t.Errorf("technical uncertainty guidance lacks %q", want)
		}
	}
	for name, work := range map[string]string{"refine": "Create `storyline/active/", "slice": "Write `slice.md`"} {
		body := commandBody(t, name)
		if strings.Count(body, guidance) != 1 || strings.Index(body, guidance) > strings.Index(body, work) || !strings.Contains(body, work) {
			t.Errorf("%s must contain the guidance once before %s", name, work)
		}
	}
}

func TestImportCanFixARefWithEdit(t *testing.T) {
	body := commandBody(t, "import")
	for _, want := range []string{"storyline edit <ID> --ref <KEY>", "--remove-ref"} {
		if !strings.Contains(body, want) {
			t.Errorf("import lacks %q", want)
		}
	}
}

func TestAC_1_2_DefaultSelectionExcludesBlocked(t *testing.T) {
	for _, tc := range []struct{ name, want string }{
		{"apply", "first story with `status: in-progress`, otherwise the first with `status: ready`"},
		{"verify", "first story with `status: in-progress`"},
		{"done", "first story with `status: in-progress`"},
	} {
		if body := commandBody(t, tc.name); !strings.Contains(body, tc.want) {
			t.Errorf("%s: default selection missing %q", tc.name, tc.want)
		}
	}
}

func TestAC_1_3_VerifyRejectsBlockedBeforeCheckingTasks(t *testing.T) {
	body := commandBody(t, "verify")
	guard := "If the story is `blocked`, stop and tell the user to run `storyline unblock <ID>` before verification."
	if pos, tasks := strings.Index(body, guard), strings.Index(body, "Check that every task"); pos < 0 || tasks < 0 || pos > tasks {
		t.Fatalf("verify must check for a blocked story before checking tasks; body: %s", body)
	}
}

func TestAC_1_1_BlockAndUnblockCommands(t *testing.T) {
	for _, tc := range []struct{ name, command string }{
		{"block", "storyline block <ID> --reason"},
		{"unblock", "storyline unblock <ID>"},
	} {
		body := commandBody(t, tc.name)
		for _, want := range []string{tc.command, ArgsPlaceholder, "If a `storyline` command fails"} {
			if !strings.Contains(body, want) {
				t.Errorf("%s missing %q", tc.name, want)
			}
		}
	}
}
