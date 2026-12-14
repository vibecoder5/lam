package paramcheck

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strings"
)

const DefaultMax = 5

// Check reports signatures that exceed max in the given files and directories.
func Check(paths []string, max int) ([]string, error) {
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

func checkFile(path string, max int, findings *[]string) error {
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, path, nil, parser.SkipObjectResolution)
	if err != nil {
		return err
	}
	for _, node := range file.Decls {
		decl, ok := node.(*ast.FuncDecl)
		if !ok {
			continue
		}
		count := decl.Type.Params.NumFields()
		if count > max {
			*findings = append(*findings, fmt.Sprintf("%s: %s has %d parameters (maximum %d). Consider grouping related parameters in a struct.",
				positions.PositionFor(decl.Name.Pos(), false), decl.Name.Name, count, max))
		}
	}
	return nil
}
