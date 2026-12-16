package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParamcheckExclusions(t *testing.T) {
	dir := t.TempDir()
	files := map[string]string{
		"legacy/api.go":        "package legacy\nfunc Excluded(a int) {}\n",
		"legacy/nested/api.go": "package nested\nfunc Nested(a int) {}\n",
		"other/legacy/api.go":  "package legacy\nfunc SameName(a int) {}\n",
		"api.go": `package api
type API struct{}
//nolint:paramcheck // External interface.
func Hidden(a int) {}
//nolint:other,paramcheck // External interface.
func (API) HiddenMethod(a int) {}
//nolint:other // This directive only applies to another linter.
func Visible(a int) {}
`,
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	configPath := filepath.Join(dir, ".metalinter.yml")
	cfg := `version: "2"
linters:
  default: none
  enable: [paramcheck]
  settings:
    paramcheck:
      max: 0
      exclude-packages: [legacy]
`
	if err := os.WriteFile(configPath, []byte(cfg), 0644); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{dir, filepath.Join(dir, "legacy", "api.go")} {
		var out, stderr bytes.Buffer
		code := run([]string{"run", "-c", configPath, path}, &out, &stderr)
		if path != dir {
			if code != 0 || out.Len() != 0 || stderr.Len() != 0 {
				t.Fatalf("excluded file: exit = %d, stdout = %q, stderr = %q", code, &out, &stderr)
			}
			continue
		}
		if code != 1 || stderr.Len() != 0 || strings.Count(out.String(), "\n") != 3 {
			t.Fatalf("exit = %d, stdout = %q, stderr = %q", code, &out, &stderr)
		}
		for _, name := range []string{"Visible", "Nested", "SameName"} {
			if !strings.Contains(out.String(), name+" has 1 parameters") {
				t.Errorf("missing diagnostic for %s in %q", name, &out)
			}
		}
	}
}

func TestRunWithConfig(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.go")
	if err := os.WriteFile(path, []byte("package sample\nfunc AtLimit(a int) {}\nfunc OverLimit(a, b int) {}\n"), 0644); err != nil {
		t.Fatal(err)
	}
	configPath := filepath.Join(dir, ".metalinter.yml")
	tests := []struct {
		name   string
		config string
		code   int
		output string
		err    string
	}{
		{
			name:   "enable with custom threshold",
			config: "version: \"2\"\nlinters:\n  default: none\n  enable: [paramcheck]\n  settings:\n    paramcheck:\n      max: 1\n",
			code:   1,
			output: "OverLimit has 2 parameters (maximum 1). Consider grouping related parameters in a struct. (paramcheck)",
		},
		{
			name:   "disable and use default threshold",
			config: "version: \"2\"\nlinters:\n  default: all\n  disable: [deprecatedcheck]\n",
		},
		{
			name:   "reject unknown setting",
			config: "version: \"2\"\nlinters:\n  settings:\n    paramcheck:\n      limit: 1\n",
			code:   2,
			err:    "field limit not found",
		},
		{
			name:   "reject unknown linter",
			config: "version: \"2\"\nlinters:\n  enable: [typo]\n",
			code:   2,
			err:    "unknown linter",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := os.WriteFile(configPath, []byte(tt.config), 0644); err != nil {
				t.Fatal(err)
			}
			var out, stderr bytes.Buffer
			code := run([]string{"run", "--config", configPath, path}, &out, &stderr)
			if code != tt.code {
				t.Fatalf("exit code = %d, want %d; stderr: %s", code, tt.code, &stderr)
			}
			wantOut := ""
			if tt.output != "" {
				wantOut = path + ":3:6: " + tt.output + "\n"
			}
			if out.String() != wantOut {
				t.Errorf("stdout = %q, want %q", out.String(), wantOut)
			}
			if (tt.err == "" && stderr.Len() > 0) || !strings.Contains(stderr.String(), tt.err) {
				t.Errorf("stderr = %q, want %q", stderr.String(), tt.err)
			}
		})
	}
}
