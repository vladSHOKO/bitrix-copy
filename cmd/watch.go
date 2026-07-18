package cmd

import (
	"BitrixCopyChanges/internal/app"

	"github.com/spf13/cobra"
)

var watchCmd = &cobra.Command{
	Use:   "watch",
	Short: "Watch source directories for changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.RunWatch(app.Options{
			ConfigPath: options.configPath,
			Verbose:    options.verbose,
		})
	},
}

func init() {
	rootCmd.AddCommand(watchCmd)
}
