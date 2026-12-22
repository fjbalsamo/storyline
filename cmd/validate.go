package cmd

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/fjbalsamo/storyline/internal/backlog"
	"github.com/fjbalsamo/storyline/internal/config"
	"github.com/fjbalsamo/storyline/internal/story"
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate the backlog file",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, _ []string) error {
		path, _ := cmd.Flags().GetString("backlog")

		return validateWithClock(path, cmd.OutOrStdout(), cmd.ErrOrStderr(), time.Now)
	},
}

// validateWithClock checks the project and reports blocked stories using a
// clock supplied by the caller, without changing successful stdout output.
func validateWithClock(path string, out, warnings io.Writer, now func() time.Time) error {
	b, err := backlog.Load(path)
	if err != nil {
		return err
	}
	if err := validateAll(b, projectRoot(path)); err != nil {
		return fmt.Errorf("%s is invalid:\n%w", path, err)
	}
	cfgPath := filepath.Join(filepath.Dir(path), "config.yaml")
	if err := validateConfig(cfgPath); err != nil {
		return err
	}

	noun := "stories"
	if len(b.Items) == 1 {
		noun = "story"
	}
	fmt.Fprintf(out, "✓ %s is valid (%d %s)\n", path, len(b.Items), noun)
	if _, err := os.Stat(cfgPath); err == nil {
		fmt.Fprintf(out, "✓ %s is valid\n", cfgPath)
	}

	today := now()
	todayUTC := time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, time.UTC)
	for _, item := range b.Items {
		if item.Status != backlog.StatusBlocked {
			continue
		}
		// Validation above guarantees both fields and a parseable date.
		blockedDate, _ := time.Parse("2006-01-02", *item.BlockedDate)
		days := int(todayUTC.Sub(blockedDate).Hours() / 24)
		unit := "days"
		if days == 1 {
			unit = "day"
		}
		if _, err := fmt.Fprintf(warnings, "warning: %s blocked for %d %s: %s\n", item.ID, days, unit, *item.BlockedReason); err != nil {
			return err
		}
	}
	return nil
}

// validateConfig checks config.yaml when it exists; a missing file is fine so
// projects created before it existed keep working.
func validateConfig(path string) error {
	c, err := config.Load(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return fmt.Errorf("%s is invalid:\n%w", path, err)
	}
	if err := c.Validate(); err != nil {
		return fmt.Errorf("%s is invalid:\n%w", path, err)
	}
	return nil
}

func init() {
	rootCmd.AddCommand(validateCmd)
}

// projectRoot is the directory story paths are relative to: the parent of
// the directory holding the backlog (storyline/backlog.yaml → project root).
func projectRoot(backlogPath string) string {
	return filepath.Dir(filepath.Dir(backlogPath))
}

// validateAll runs the backlog checks and then the story checks for every
// item that points to a story.md.
func validateAll(b *backlog.Backlog, root string) error {
	errs := []error{b.Validate()}
	for _, it := range b.Items {
		if it.Story == "" {
			continue
		}
		errs = append(errs, story.Check(root, it.ID, string(it.Status), it.Story))
	}
	return errors.Join(errs...)
}
