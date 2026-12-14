// Command install-skills copies repository skills into another repository.
package main

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	if len(os.Args) != 2 || os.Args[1] == "-h" || os.Args[1] == "--help" {
		fmt.Fprintln(os.Stderr, "Usage from the source repository root: go run ./scripts/install-skills <target-repo>")
		if len(os.Args) == 2 {
			return
		}
		os.Exit(2)
	}
	if err := install("skills", os.Args[1]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func install(source, target string) error {
	info, err := os.Stat(target)
	if err != nil {
		return fmt.Errorf("open target repository: %w", err)
	}
	if !info.IsDir() {
		return fmt.Errorf("target repository %q must be a directory", target)
	}
	entries, err := os.ReadDir(source)
	if err != nil {
		return fmt.Errorf("read source skills: %w", err)
	}
	destination := filepath.Join(target, ".agents", "skills")
	var names []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		manifest, err := os.Lstat(filepath.Join(source, name, "SKILL.md"))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			return err
		}
		if !manifest.Mode().IsRegular() {
			return fmt.Errorf("%s/SKILL.md must be a regular file", name)
		}
		path := filepath.Join(destination, name)
		if _, err := os.Lstat(path); err == nil {
			return fmt.Errorf("skill already exists at %q", path)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return err
		}
		names = append(names, name)
	}
	if len(names) == 0 {
		return fmt.Errorf("no skills found in %q", source)
	}
	if err := os.MkdirAll(destination, 0755); err != nil {
		return err
	}
	for _, name := range names {
		path := filepath.Join(destination, name)
		if err := os.Mkdir(path, 0755); err != nil {
			return err
		}
		if err := os.CopyFS(path, os.DirFS(filepath.Join(source, name))); err != nil {
			return fmt.Errorf("copy skill %q into %q: %w", name, path, err)
		}
		fmt.Println("Installed", path)
	}
	return nil
}
