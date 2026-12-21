package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/fjbalsamo/storyline/internal/backlog"
	"github.com/spf13/cobra"
)

var blockCmd = &cobra.Command{
	Use:   "block <id>",
	Short: "Mark an in-progress story as blocked",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, _ := cmd.Flags().GetString("backlog")
		reason, _ := cmd.Flags().GetString("reason")
		reason = strings.TrimSpace(reason)
		if reason == "" {
			return fmt.Errorf("--reason must not be empty")
		}
		b, err := backlog.Load(path)
		if err != nil {
			return err
		}
		it, ok := b.Find(args[0])
		if !ok {
			return fmt.Errorf("%s not found in backlog", args[0])
		}
		if it.Status != backlog.StatusInProgress {
			return fmt.Errorf("%s is %s; only in-progress stories can be blocked", it.ID, it.Status)
		}
		it.Status = backlog.StatusBlocked
		it.BlockedReason = &reason
		date := time.Now().Format("2006-01-02")
		it.BlockedDate = &date
		if err := validateAll(b, projectRoot(path)); err != nil {
			return fmt.Errorf("not saved, %s would be invalid:\n%w", path, err)
		}
		if err := b.Save(path); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "✓ %s: in-progress → blocked\n", it.ID)
		return nil
	},
}

func init() {
	blockCmd.Flags().String("reason", "", "reason the story is blocked")
	_ = blockCmd.MarkFlagRequired("reason")
	rootCmd.AddCommand(blockCmd)
}
