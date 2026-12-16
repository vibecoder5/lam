package paramcheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"runtime"
	"strings"
)

const DefaultMax = 5

// Check reports signatures that exceed max in the given files and directories.
func Check(paths []string, max int, excludePackages []string) ([]string, error) {
	excluded := make(map[string]bool, len(excludePackages))
	for _, path := range excludePackages {
		key, err := directoryKey(path)
		if err != nil {
			return nil, err
		}
		excluded[key] = true
	}
	var findings []string
	if len(paths) == 0 {
		paths = []string{"."}
	}
	for _, root := range paths {
		err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if entry.IsDir() {
				name := entry.Name()
				if path != filepath.Clean(root) && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || name == "vendor" || name == "testdata") {
					return filepath.SkipDir
				}
				return nil
			}
			if entry.Type().IsRegular() && filepath.Ext(path) == ".go" {
				if len(excluded) > 0 {
					key, err := directoryKey(filepath.Dir(path))
					if err != nil {
						return err
					}
					if excluded[key] {
						return nil
					}
				}
				return checkFile(path, max, &findings)
			}
			return nil
		})
		if err != nil {
			return findings, err
		}
	}
	return findings, nil
}

func directoryKey(path string) (string, error) {
	path, err := filepath.Abs(path)
	if runtime.GOOS == "windows" {
		path = strings.ToLower(path)
	}
	return path, err
}

func checkFile(path string, max int, findings *[]string) error {
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, path, nil, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	for _, node := range file.Decls {
		decl, ok := node.(*ast.FuncDecl)
		if !ok {
			continue
		}
		count := decl.Type.Params.NumFields()
		if count > max && !hasSuppression(decl.Doc) {
			*findings = append(*findings, fmt.Sprintf("%s: %s has %d parameters (maximum %d). Consider grouping related parameters in a struct.",
				positions.PositionFor(decl.Name.Pos(), false), decl.Name.Name, count, max))
		}
	}
	return nil
}

func hasSuppression(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, comment := range doc.List {
		list, ok := strings.CutPrefix(comment.Text, "//nolint:")
		if !ok {
			continue
		}
		list, _, _ = strings.Cut(list, "//")
		for _, name := range strings.Split(list, ",") {
			if strings.TrimSpace(name) == "paramcheck" {
				return true
			}
		}
	}
	return false
}
