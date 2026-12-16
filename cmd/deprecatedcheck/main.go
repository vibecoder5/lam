package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/vibecoder5/lam/internal/deprecatedcheck"
)

func main() {
	base := flag.String("base", deprecatedcheck.DefaultBase, "base Git ref")
	var excluded []string
	flag.Func("exclude-package", "package directory to exclude (repeatable)", func(path string) error {
		if path == "" {
			return fmt.Errorf("package directory must not be empty")
		}
		excluded = append(excluded, path)
		return nil
	})
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: deprecatedcheck [flags]\nCheck committed Go changes from the merge base to HEAD.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	findings, err := deprecatedcheck.Check(*base, excluded)
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(2)
	}
	for _, finding := range findings {
		fmt.Println(finding)
	}
	if len(findings) > 0 {
		os.Exit(1)
	}
}
