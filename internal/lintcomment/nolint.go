package lintcomment

import (
	"go/ast"
	"strings"
)

// HasSuppression reports whether doc names linter in a nolint directive.
func HasSuppression(doc *ast.CommentGroup, linter string) bool {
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
			if strings.TrimSpace(name) == linter {
				return true
			}
		}
	}
	return false
}
