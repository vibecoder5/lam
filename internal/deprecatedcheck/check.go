package deprecatedcheck

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"

	"github.com/vibecoder5/lam/internal/lintcomment"
)

const DefaultBase = "origin/main"

// Check reports changes to deprecated Go code between the merge base and HEAD.
func Check(base string, excludePackages []string) ([]string, error) {
	root, err := git("rev-parse", "--show-toplevel")
	if err != nil {
		return nil, err
	}
	rootDir := strings.TrimRight(string(root), "\r\n")
	excluded := make(map[string]bool, len(excludePackages))
	for _, directory := range excludePackages {
		absolute, err := filepath.Abs(directory)
		if err != nil {
			return nil, err
		}
		relative, err := filepath.Rel(rootDir, absolute)
		if err != nil || !filepath.IsLocal(relative) {
			return nil, fmt.Errorf("excluded package %q must be within the Git repository", directory)
		}
		excluded[filepath.ToSlash(relative)] = true
	}
	inRepo := func(args ...string) ([]byte, error) {
		return git(append([]string{"-C", rootDir}, args...)...)
	}
	head, err := inRepo("rev-parse", "--verify", "HEAD")
	if err != nil {
		return nil, err
	}
	headRef := strings.TrimSpace(string(head))
	baseCommit, err := inRepo("rev-parse", "--verify", "--end-of-options", base+"^{commit}")
	if err != nil {
		return nil, err
	}
	mergeBase, err := inRepo("merge-base", strings.TrimSpace(string(baseCommit)), headRef)
	if err != nil {
		return nil, err
	}
	baseRef := strings.TrimSpace(string(mergeBase))
	changed, err := inRepo("diff", "--no-renames", "--name-only", "-z", baseRef, headRef, "--")
	if err != nil {
		return nil, err
	}
	dirs := make(map[string]bool)
	var changedGo []string
	for _, name := range nulPaths(changed) {
		if strings.HasSuffix(name, ".go") && !excluded[path.Dir(name)] {
			changedGo = append(changedGo, name)
			dirs[path.Dir(name)] = true
		}
	}
	if len(changedGo) == 0 {
		return nil, nil
	}

	before, err := inRepo("ls-tree", "-r", "--name-only", "-z", baseRef)
	if err != nil {
		return nil, err
	}
	oldFiles := make(map[string]sourceFile)
	deprecatedPackages := make(map[string]string)
	for _, name := range nulPaths(before) {
		dir := path.Dir(name)
		if !dirs[dir] || !strings.HasSuffix(name, ".go") {
			continue
		}
		file, err := readSource(inRepo, baseRef, name)
		if err != nil {
			return nil, err
		}
		oldFiles[name] = file
		if file.deprecatedPackage {
			deprecatedPackages[dir] = file.packageName
		}
	}

	after, err := inRepo("ls-tree", "-r", "--name-only", "-z", headRef)
	if err != nil {
		return nil, err
	}
	headPaths := nulPaths(after)
	slices.Sort(headPaths)
	var findings []string
	for _, name := range changedGo {
		if pkg, ok := deprecatedPackages[path.Dir(name)]; ok {
			findings = append(findings, fmt.Sprintf("%s:1: deprecated package %s changed", name, pkg))
			continue
		}
		old := oldFiles[name]
		if !slices.ContainsFunc(old.declarations, declaration.checked) {
			continue
		}
		var current sourceFile
		if _, exists := slices.BinarySearch(headPaths, name); exists {
			current, err = readSource(inRepo, headRef, name)
			if err != nil {
				return nil, err
			}
		}
		for _, decl := range old.declarations {
			if decl.checked() && !slices.ContainsFunc(current.declarations, decl.unchangedOrSuppressed) {
				findings = append(findings, fmt.Sprintf("%s:%d: deprecated %s changed (base revision)", name, decl.line, decl.name))
			}
		}
	}
	return findings, nil
}

type sourceFile struct {
	packageName       string
	deprecatedPackage bool
	declarations      []declaration
}

type declaration struct {
	name       string
	source     string
	line       int
	deprecated bool
	suppressed bool
}

func (d declaration) checked() bool {
	return d.deprecated && !d.suppressed
}

func (d declaration) unchangedOrSuppressed(other declaration) bool {
	return d.name == other.name && (d.source == other.source || other.suppressed)
}

func readSource(runGit func(...string) ([]byte, error), ref, name string) (sourceFile, error) {
	source, err := runGit("show", ref+":"+name)
	if err != nil {
		return sourceFile{}, err
	}
	positions := token.NewFileSet()
	file, err := parser.ParseFile(positions, name, source, parser.ParseComments|parser.SkipObjectResolution)
	if err != nil {
		return sourceFile{}, err
	}
	result := sourceFile{packageName: file.Name.Name, deprecatedPackage: deprecated(file.Doc)}
	add := func(label string, node ast.Node, doc, groupDoc *ast.CommentGroup) {
		start, end := positions.PositionFor(node.Pos(), false), positions.PositionFor(node.End(), false)
		snippet := string(source[start.Offset:end.Offset])
		if doc != nil {
			docStart := positions.PositionFor(doc.Pos(), false).Offset
			snippet = string(source[docStart:start.Offset]) + snippet
		}
		result.declarations = append(result.declarations, declaration{
			name: label, source: snippet, line: start.Line,
			deprecated: deprecated(doc) || deprecated(groupDoc),
			suppressed: lintcomment.HasSuppression(doc, "deprecatedcheck") || lintcomment.HasSuppression(groupDoc, "deprecatedcheck"),
		})
	}
	for _, decl := range file.Decls {
		switch decl := decl.(type) {
		case *ast.FuncDecl:
			label := "function " + decl.Name.Name
			if decl.Recv != nil {
				label = "method " + receiverName(decl.Recv.List[0].Type) + "." + decl.Name.Name
			}
			add(label, decl, decl.Doc, nil)
		case *ast.GenDecl:
			for _, spec := range decl.Specs {
				typed, ok := spec.(*ast.TypeSpec)
				if !ok {
					continue
				}
				if _, ok := typed.Type.(*ast.StructType); !ok {
					continue
				}
				label := "struct " + typed.Name.Name
				if !decl.Lparen.IsValid() {
					add(label, decl, decl.Doc, nil)
					continue
				}
				add(label, typed, typed.Doc, decl.Doc)
				if decl.Doc != nil {
					docStart := positions.PositionFor(decl.Doc.Pos(), false).Offset
					docEnd := positions.PositionFor(decl.Doc.End(), false).Offset
					result.declarations[len(result.declarations)-1].source += "\n" + string(source[docStart:docEnd])
				}
			}
		}
	}
	return result, nil
}

func receiverName(expr ast.Expr) string {
	switch expr := expr.(type) {
	case *ast.Ident:
		return expr.Name
	case *ast.StarExpr:
		return receiverName(expr.X)
	case *ast.IndexExpr:
		return receiverName(expr.X)
	case *ast.IndexListExpr:
		return receiverName(expr.X)
	default:
		return "?"
	}
}

func deprecated(doc *ast.CommentGroup) bool {
	for _, paragraph := range strings.Split(doc.Text(), "\n\n") {
		if strings.HasPrefix(paragraph, "Deprecated:") {
			return true
		}
	}
	return false
}

func nulPaths(output []byte) []string {
	if len(output) == 0 {
		return nil
	}
	return strings.Split(string(bytes.TrimSuffix(output, []byte{0})), "\x00")
}

func git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	output, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %v: %w %s", args, err, strings.TrimSpace(stderr.String()))
	}
	return output, nil
}
