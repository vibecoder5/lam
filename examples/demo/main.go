// Command demo runs deprecatedcheck against a temporary Git repository.
package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

const api = `package example

// Deprecated: Use Current.
func Old() int { return 1 }

// Deprecated: Use CurrentOptions.
type OldOptions struct {
	Size int
}

// Deprecated: Use Current.
func (OldOptions) Value() int { return 1 }

func Current() int { return 1 }
`

func main() {
	if err := demo(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func demo() error {
	temp, err := os.MkdirTemp("", "deprecatedcheck-")
	if err != nil {
		return err
	}
	repo := filepath.Join(temp, "repo")
	if err := os.MkdirAll(filepath.Join(repo, "legacy"), 0755); err != nil {
		return err
	}
	defer fmt.Println("Demo repository:", repo)

	binary := filepath.Join(temp, "deprecatedcheck")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	if err := run("", "go", "build", "-o", binary, "./cmd/deprecatedcheck"); err != nil {
		return err
	}
	for _, args := range [][]string{
		{"init", "--quiet"},
		{"config", "user.name", "Deprecatedcheck Demo"},
		{"config", "user.email", "demo@example.com"},
		{"config", "commit.gpgsign", "false"},
	} {
		if err := run(repo, "git", args...); err != nil {
			return err
		}
	}

	doc := "// Package legacy contains the old API.\n//\n// Deprecated: Use the current API.\npackage legacy\n"
	if err := os.WriteFile(filepath.Join(repo, "legacy", "doc.go"), []byte(doc), 0644); err != nil {
		return err
	}
	apiPath := filepath.Join(repo, "api.go")
	if err := os.WriteFile(apiPath, []byte(api), 0644); err != nil {
		return err
	}
	if err := commit(repo, "Add example API"); err != nil {
		return err
	}
	if err := run(repo, "git", "branch", "baseline"); err != nil {
		return err
	}

	current := strings.Replace(api, "func Current() int { return 1 }", "func Current() int { return 2 }", 1)
	if err := os.WriteFile(apiPath, []byte(current), 0644); err != nil {
		return err
	}
	if err := commit(repo, "Update current API"); err != nil {
		return err
	}
	fmt.Println("Current API change (expected exit code 0)")
	if err := run(repo, binary, "-base", "baseline"); err != nil {
		return fmt.Errorf("expected exit code 0: %w", err)
	}

	changed := strings.NewReplacer(
		"func Old() int { return 1 }", "func Old() int { return 2 }",
		"Size int", "Size string",
		"Value() int { return 1 }", "Value() int { return 2 }",
	).Replace(current)
	if err := os.WriteFile(apiPath, []byte(changed), 0644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(repo, "legacy", "extra.go"), []byte("package legacy\n"), 0644); err != nil {
		return err
	}
	if err := commit(repo, "Update deprecated API"); err != nil {
		return err
	}
	fmt.Println("Deprecated API changes (expected exit code 1)")
	err = run(repo, binary, "-base", "baseline")
	if status, ok := err.(*exec.ExitError); !ok || status.ExitCode() != 1 {
		return fmt.Errorf("expected exit code 1, got %v", err)
	}
	return nil
}

func commit(repo, message string) error {
	if err := run(repo, "git", "add", "."); err != nil {
		return err
	}
	return run(repo, "git", "commit", "--quiet", "-m", message)
}

func run(dir, name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
