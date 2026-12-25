package nocommentedcode

import (
	"go/ast"
	"strings"
	"unicode"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the nocommentedcode analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "nocommentedcode",
		Doc:  "reports comments that look like commented-out Go code (assignments and method calls)",
		Run:  run,
	}
}

var skipPrefixes = []string{
	"TODO",
	"FIXME",
	"NOTE",
	"HACK",
	"XXX",
	"BUG",
	"nolint",
	"go:",
	"Output:",
	"Unordered output:",
	"#",
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, true)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkComments(pass, f)
	}
	return nil, nil
}

func checkComments(pass *analysis.Pass, f *ast.File) {
	docComments := collectDocComments(f)
	for _, cg := range f.Comments {
		if docComments[cg] {
			continue
		}
		checkCommentGroup(pass, cg)
	}
}

func checkCommentGroup(pass *analysis.Pass, cg *ast.CommentGroup) {
	for _, c := range cg.List {
		if !strings.HasPrefix(c.Text, "//") {
			continue
		}
		text := strings.TrimSpace(strings.TrimPrefix(c.Text, "//"))
		if text == "" || isSkipPrefix(text) {
			continue
		}
		if looksLikeAssignment(text) || startsWithIdentDot(text) {
			pass.Reportf(cg.Pos(), "commented-out code should be deleted, not commented; use version control to recover old code")
			return
		}
	}
}

func collectDocComments(f *ast.File) map[*ast.CommentGroup]bool {
	docs := map[*ast.CommentGroup]bool{}
	if f.Doc != nil {
		docs[f.Doc] = true
	}
	for _, decl := range f.Decls {
		if doc := declDoc(decl); doc != nil {
			docs[doc] = true
		}
	}
	return docs
}

func declDoc(decl ast.Decl) *ast.CommentGroup {
	switch d := decl.(type) {
	case *ast.GenDecl:
		return d.Doc
	case *ast.FuncDecl:
		return d.Doc
	}
	return nil
}

func isSkipPrefix(text string) bool {
	for _, p := range skipPrefixes {
		if strings.HasPrefix(text, p) {
			return true
		}
	}
	return false
}

func looksLikeAssignment(text string) bool {
	idx := strings.Index(text, ":=")
	if idx < 1 {
		return false
	}
	before := strings.TrimSpace(text[:idx])
	if before == "" {
		return false
	}
	for _, r := range before {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' && r != ',' && r != ' ' {
			return false
		}
	}
	return true
}

func startsWithIdentDot(text string) bool {
	if len(text) == 0 || !unicode.IsLower(rune(text[0])) {
		return false
	}
	dotIdx := strings.IndexByte(text, '.')
	if dotIdx < 1 || !isIdent(text[:dotIdx]) {
		return false
	}
	rest := text[dotIdx+1:]
	parenIdx := strings.IndexByte(rest, '(')
	if parenIdx < 1 || !isIdent(rest[:parenIdx]) {
		return false
	}
	// If English prose follows the closing paren (e.g. "t.Context() is already canceled"),
	// it is a comment mentioning a symbol, not commented-out code.
	if closeIdx := strings.IndexByte(rest[parenIdx+1:], ')'); closeIdx >= 0 {
		after := strings.TrimSpace(rest[parenIdx+1+closeIdx+1:])
		if len(after) > 0 && unicode.IsLetter(rune(after[0])) {
			return false
		}
	}
	return true
}

func isIdent(s string) bool {
	for _, r := range s {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '_' {
			return false
		}
	}
	return true
}
