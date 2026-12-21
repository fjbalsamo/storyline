package cmd

import (
	"fmt"

	"github.com/fjbalsamo/storyline/internal/backlog"
	"github.com/spf13/cobra"
)

var unblockCmd = &cobra.Command{
	Use:   "unblock <id>",
	Short: "Resume a blocked story",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		path, _ := cmd.Flags().GetString("backlog")
		b, err := backlog.Load(path)
		if err != nil {
			return err
		}
		if err := validateAll(b, projectRoot(path)); err != nil {
			return fmt.Errorf("%s is invalid:\n%w", path, err)
		}
		it, ok := b.Find(args[0])
		if !ok {
			return fmt.Errorf("%s not found in backlog", args[0])
		}
		if it.Status != backlog.StatusBlocked {
			return fmt.Errorf("%s is %s; only blocked stories can be unblocked", it.ID, it.Status)
		}
		it.Status = backlog.StatusInProgress
		it.BlockedReason, it.BlockedDate = nil, nil
		if err := validateAll(b, projectRoot(path)); err != nil {
			return fmt.Errorf("not saved, %s would be invalid:\n%w", path, err)
		}
		if err := b.Save(path); err != nil {
			return err
		}
		fmt.Fprintf(cmd.OutOrStdout(), "✓ %s: blocked → in-progress\n", it.ID)
		return nil
	},
}

func init() { rootCmd.AddCommand(unblockCmd) }
