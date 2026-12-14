package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
