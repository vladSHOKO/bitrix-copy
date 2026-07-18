package app

import (
	"fmt"

	"BitrixCopyChanges/internal/config"
)

type Options struct {
	ConfigPath string
	Verbose    bool
}

func RunSync(options Options) error {
	loaded, err := config.Load(options.ConfigPath)
	if err != nil {
		return err
	}

	printConfigSummary("sync", loaded, options.Verbose)
	return nil
}

func RunWatch(options Options) error {
	loaded, err := config.Load(options.ConfigPath)
	if err != nil {
		return err
	}

	printConfigSummary("watch", loaded, options.Verbose)
	fmt.Println("watch command is not implemented yet")
	return nil
}

func printConfigSummary(command string, loaded config.LoadedConfig, verbose bool) {
	fmt.Printf("%s: loaded config %s\n", command, loaded.Path)
	fmt.Printf("mappings: %d\n", len(loaded.Config.Mappings))
	fmt.Printf("debounceMs: %d\n", loaded.Config.DebounceMs)

	if len(loaded.Config.Ignore) > 0 {
		fmt.Printf("ignore rules: %d\n", len(loaded.Config.Ignore))
	}

	for index, mapping := range loaded.Config.Mappings {
		fmt.Printf("mapping %d: %s -> %s\n", index+1, mapping.From, mapping.To)
	}

	if verbose && len(loaded.Config.Ignore) > 0 {
		for index, rule := range loaded.Config.Ignore {
			fmt.Printf("ignore %d: %s\n", index+1, rule)
		}
	}
}
