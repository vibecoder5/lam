package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/vibecoder5/lam/internal/deprecatedcheck"
)

func main() {
	base := flag.String("base", deprecatedcheck.DefaultBase, "base Git ref")
	flag.Usage = func() {
		fmt.Fprintln(flag.CommandLine.Output(), "Usage: deprecatedcheck [-base <ref>]\nCheck committed Go changes from the merge base to HEAD.")
		flag.PrintDefaults()
	}
	flag.Parse()
	if flag.NArg() != 0 {
		flag.Usage()
		os.Exit(2)
	}
	findings, err := deprecatedcheck.Check(*base)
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
