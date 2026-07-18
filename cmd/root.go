package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

type cliOptions struct {
	configPath string
	verbose    bool
}

var options cliOptions

var rootCmd = &cobra.Command{
	Use:   "bitrix-copy",
	Short: "Copy changed files inside Bitrix projects",
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.PersistentFlags().StringVar(&options.configPath, "config", "", "path to config file")
	rootCmd.PersistentFlags().BoolVar(&options.verbose, "verbose", false, "enable verbose output")
}
