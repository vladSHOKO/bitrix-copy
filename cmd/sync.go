package cmd

import (
	"BitrixCopyChanges/internal/app"

	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Read config and print configured mappings",
	RunE: func(cmd *cobra.Command, args []string) error {
		return app.RunSync(app.Options{
			ConfigPath: options.configPath,
			Verbose:    options.verbose,
		})
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
