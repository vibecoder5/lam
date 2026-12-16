// Command metalinter runs the repository's linters using a shared YAML config.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/vibecoder5/lam/internal/deprecatedcheck"
	"github.com/vibecoder5/lam/internal/paramcheck"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, out, stderr io.Writer) int {
	flags := flag.NewFlagSet("metalinter run", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var configPath string
	flags.StringVar(&configPath, "config", "", "YAML configuration file")
	flags.StringVar(&configPath, "c", "", "alias for --config")
	flags.Usage = func() {
		fmt.Fprintln(stderr, "Usage: metalinter run [--config FILE] [file.go or directory ...]")
		flags.PrintDefaults()
	}
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		flags.Usage()
		return 0
	}
	if len(args) == 0 || args[0] != "run" {
		flags.Usage()
		return 2
	}
	if err := flags.Parse(args[1:]); err == flag.ErrHelp {
		return 0
	} else if err != nil {
		return 2
	}

	cfg, err := loadConfig(configPath)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	linters := []struct {
		name  string
		check func() ([]string, error)
	}{
		{"deprecatedcheck", func() ([]string, error) {
			settings := cfg.Linters.Settings.Deprecatedcheck
			return deprecatedcheck.Check(settings.Base, settings.ExcludePackages)
		}},
		{"paramcheck", func() ([]string, error) {
			settings := cfg.Linters.Settings.Paramcheck
			return paramcheck.Check(flags.Args(), settings.Max, settings.ExcludePackages)
		}},
	}
	names := make([]string, 0, len(linters))
	for _, linter := range linters {
		names = append(names, linter.name)
	}
	enabled, err := cfg.enabledLinters(names)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	exitCode := 0
	for _, linter := range linters {
		if !enabled[linter.name] {
			continue
		}
		findings, err := linter.check()
		for _, finding := range findings {
			fmt.Fprintf(out, "%s (%s)\n", finding, linter.name)
		}
		if err != nil {
			fmt.Fprintf(stderr, "%s: %v\n", linter.name, err)
			exitCode = 2
		} else if len(findings) > 0 && exitCode == 0 {
			exitCode = 1
		}
	}
	return exitCode
}
