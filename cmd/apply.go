package cmd

import (
	"github.com/pol-rivero/pkgstate/lib/commands"
	"github.com/spf13/cobra"
)

var applyCmd = &cobra.Command{
	GroupID: basicCommandsGroup.ID,
	Use:     "apply",
	Short:   "Runs fix followed by clean, including removal of orphaned and optional packages.",
	Run: func(cmd *cobra.Command, args []string) {
		SetUpLogger(cmd)
		noConfirm, err := cmd.Flags().GetBool("yes")
		if err != nil {
			panic(err)
		}
		commands.Fix(noConfirm, false)
		commands.Clean(noConfirm)
	},
}

func init() {
	rootCmd.AddCommand(applyCmd)

	applyCmd.Args = cobra.NoArgs
	applyCmd.Flags().BoolP("yes", "y", false, "Apply changes and clean up packages without confirmation.")
}
