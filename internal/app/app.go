package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"BitrixCopyChanges/internal/config"
	"BitrixCopyChanges/internal/ignore"
	"BitrixCopyChanges/internal/mapping"
	"BitrixCopyChanges/internal/syncer"
	"BitrixCopyChanges/internal/watcher"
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
	result, err := syncer.Sync(resolution.Mappings, syncer.Options{
		IgnoreMatcher: ignore.New(loaded.Config.Ignore),
		Verbose:       options.Verbose,
		Writer:        os.Stdout,
	})
	printSyncSummary(result)
	if err != nil {
		return fmt.Errorf("sync completed with errors: %w", err)
	}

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
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return watcher.Watch(ctx, resolution.Mappings, watcher.Options{
		IgnoreMatcher: ignore.New(loaded.Config.Ignore),
		Debounce:      time.Duration(loaded.Config.DebounceMs) * time.Millisecond,
		Writer:        os.Stdout,
	})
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

func printSyncSummary(result syncer.Result) {
	fmt.Printf("copied files: %d\n", result.Copied)
	fmt.Printf("skipped files: %d\n", result.Skipped)
	fmt.Printf("errors: %d\n", result.Errors)
}
