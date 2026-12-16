package deprecatedcheck

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestCheck(t *testing.T) {
	previousDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := os.Chdir(previousDir); err != nil {
			t.Error(err)
		}
	})
	runGit := func(args ...string) {
		t.Helper()
		if _, err := git(args...); err != nil {
			t.Fatal(err)
		}
	}
	write := func(name, contents string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(name), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(contents), 0644); err != nil {
			t.Fatal(err)
		}
	}
	runGit("init", "--quiet")
	runGit("config", "user.name", "Test")
	runGit("config", "user.email", "test@example.com")
	runGit("config", "commit.gpgsign", "false")
	write("legacy/doc.go", "// Deprecated: Use the new package.\npackage legacy\n")
	write("legacy/nested/doc.go", "// Deprecated: Use the new package.\npackage nested\n")
	write("api.go", `package api
// Deprecated: Use New.
func Old() {}
// Deprecated: Use New.
func Removed() {}
// Deprecated: Use New.
type OldType struct { Field int }
// Deprecated: Use New.
func (OldType) OldMethod() {}
// Deprecated: Use New.
func Untouched() {}
func New() {}
// Deprecated: Use New.
func SuppressedInHead() {}
// Deprecated: Use New.
//
//nolint:deprecatedcheck
type RemovedWithSuppression struct{}
`)
	runGit("add", ".")
	runGit("commit", "-qm", "base")
	runGit("branch", "comparison")
	write("legacy/extra.go", "package legacy\n")
	write("legacy/nested/extra.go", "package nested\n")
	write("api.go", `package api
func Old() {}
// Deprecated: Use New.
type OldType struct { Field string }
// Deprecated: Use New.
func (OldType) OldMethod() { println("changed") }
// Deprecated: Use New.
func Untouched() {}
// Deprecated: Just marked in this change.
func New() { println("changed") }
//nolint:deprecatedcheck // This change is allowed.
func SuppressedInHead() { println("changed") }
`)
	runGit("add", ".")
	runGit("commit", "-qm", "change")

	got, err := Check("comparison", nil)
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		"api.go:3: deprecated function Old changed (base revision)",
		"api.go:5: deprecated function Removed changed (base revision)",
		"api.go:7: deprecated struct OldType changed (base revision)",
		"api.go:9: deprecated method OldType.OldMethod changed (base revision)",
		"legacy/extra.go:1: deprecated package legacy changed",
		"legacy/nested/extra.go:1: deprecated package nested changed",
	}
	if !slices.Equal(got, want) {
		t.Fatalf("findings = %q, want %q", got, want)
	}
	got, err = Check("comparison", []string{"legacy"})
	if err != nil {
		t.Fatal(err)
	}
	want = slices.Delete(want, 4, 5)
	if !slices.Equal(got, want) {
		t.Fatalf("with package exclusion: findings = %q, want %q", got, want)
	}
}
