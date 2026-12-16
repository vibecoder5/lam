// Command paramcheck warns about Go functions with long parameter lists.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/vibecoder5/lam/internal/paramcheck"
)

func main() {
	max := flag.Int("max", paramcheck.DefaultMax, "maximum number of parameters before warning")
	var excluded []string
	flag.Func("exclude-package", "package directory to exclude (repeatable)", func(path string) error {
		if path == "" {
			return fmt.Errorf("package directory must not be empty")
		}
		excluded = append(excluded, path)
		return nil
	})
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: paramcheck [flags] [file.go or directory ...]")
		flag.PrintDefaults()
	}
	flag.Parse()
	if *max < 0 {
		fmt.Fprintln(os.Stderr, "-max must be non-negative")
		os.Exit(2)
	}
	findings, err := paramcheck.Check(flag.Args(), *max, excluded)
	for _, finding := range findings {
		fmt.Println(finding)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
}
