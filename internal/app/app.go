package app

import (
	"fmt"

	"BitrixCopyChanges/internal/config"
	"BitrixCopyChanges/internal/mapping"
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

	resolution, err := mapping.Resolve(loaded.ProjectRoot, loaded.Config.Mappings)
	if err != nil {
		return err
	}

	printConfigSummary("sync", loaded, resolution, options.Verbose)
	return nil
}

func RunWatch(options Options) error {
	loaded, err := config.Load(options.ConfigPath)
	if err != nil {
		return err
	}

	resolution, err := mapping.Resolve(loaded.ProjectRoot, loaded.Config.Mappings)
	if err != nil {
		return err
	}

	printConfigSummary("watch", loaded, resolution, options.Verbose)
	fmt.Println("watch command is not implemented yet")
	return nil
}

func printConfigSummary(command string, loaded config.LoadedConfig, resolution mapping.Resolution, verbose bool) {
	fmt.Printf("%s: loaded config %s\n", command, loaded.Path)
	fmt.Printf("project root: %s\n", loaded.ProjectRoot)
	fmt.Printf("mappings: %d\n", len(loaded.Config.Mappings))
	fmt.Printf("resolved mappings: %d\n", len(resolution.Mappings))
	fmt.Printf("debounceMs: %d\n", loaded.Config.DebounceMs)

	if len(loaded.Config.Ignore) > 0 {
		fmt.Printf("ignore rules: %d\n", len(loaded.Config.Ignore))
	}

	for _, warning := range resolution.Warnings {
		fmt.Printf("warning: %s\n", warning)
	}

	for index, mapping := range loaded.Config.Mappings {
		fmt.Printf("mapping %d: %s -> %s\n", index+1, mapping.From, mapping.To)
	}

	for index, resolved := range resolution.Mappings {
		fmt.Printf("resolved %d: %s -> %s\n", index+1, resolved.SourceRoot, resolved.TargetRoot)
	}

	if verbose && len(loaded.Config.Ignore) > 0 {
		for index, rule := range loaded.Config.Ignore {
			fmt.Printf("ignore %d: %s\n", index+1, rule)
		}
	}
}
