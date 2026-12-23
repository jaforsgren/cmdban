package main

import (
	"flag"
	"fmt"
	"os"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/jaforsgren/cmdban/internal/appdir"
	"github.com/jaforsgren/cmdban/internal/applog"
	"github.com/jaforsgren/cmdban/internal/config"
	"github.com/jaforsgren/cmdban/internal/ui"
	"github.com/jaforsgren/cmdban/internal/version"
)

func main() {
	showVersion := flag.Bool("version", false, "print the version and exit")
	logPath := flag.String("log", "", "also write the session log to this `path`")
	flag.Usage = printUsage
	flag.Parse()

	if *showVersion {
		fmt.Println("cmdban " + version.String())
		return
	}

	if err := run(*logPath); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(logPath string) error {
	logs := applog.NewBuffer()
	if err := logs.Init(logPath); err != nil {
		return err
	}
	defer logs.Close()
	logs.Log("cmdban %s starting", version.Version)
	if err := appdir.MigrateLegacyFiles(logs); err != nil {
		logs.LogError("Migrate config files", appdir.Dir(), err)
	}

	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}
	if err := cfg.EnsureTaskDirectory(); err != nil {
		return fmt.Errorf("creating task directory: %w", err)
	}

	program := tea.NewProgram(ui.NewModel(cfg, logs), tea.WithAltScreen(), tea.WithMouseCellMotion())
	if _, err := program.Run(); err != nil {
		return fmt.Errorf("running program: %w", err)
	}
	return nil
}

func printUsage() {
	output := flag.CommandLine.Output()
	fmt.Fprintln(output, "Usage: cmdban [--log path] [--version]")
	flag.PrintDefaults()
	fmt.Fprintln(output)
	fmt.Fprint(output, ui.NewCommandRegistry().GenerateHelpText())
}
