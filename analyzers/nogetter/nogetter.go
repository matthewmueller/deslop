package nogetter

import (
	"go/ast"
	"strings"
	"unicode"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the nogetter analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "nogetter",
		Doc:  "reports Get-prefixed method names",
		Run:  run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, true)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		for _, decl := range f.Decls {
			checkDecl(pass, decl)
		}
	}
	return nil, nil
}

func checkDecl(pass *analysis.Pass, decl ast.Decl) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil {
			return
		}
		checkMethod(pass, d.Name, d.Doc)
	case *ast.GenDecl:
		checkInterfaceDecl(pass, d)
	}
}

func checkInterfaceDecl(pass *analysis.Pass, gen *ast.GenDecl) {
	for _, spec := range gen.Specs {
		ts, ok := spec.(*ast.TypeSpec)
		if !ok {
			continue
		}
		iface, ok := ts.Type.(*ast.InterfaceType)
		if !ok || iface.Methods == nil {
			continue
		}
		for _, field := range iface.Methods.List {
			for _, name := range field.Names {
				checkMethod(pass, name, field.Doc)
			}
		}
	}
}

func checkMethod(pass *analysis.Pass, ident *ast.Ident, doc *ast.CommentGroup) {
	methodName := ident.Name
	if !strings.HasPrefix(methodName, "Get") {
		return
	}
	suffix := strings.TrimPrefix(methodName, "Get")
	if len(suffix) == 0 || !unicode.IsUpper(rune(suffix[0])) {
		return
	}
	if hasImplementsComment(doc) {
		return
	}
	pass.Reportf(
		ident.Pos(),
		"method %s should be renamed to %s; avoid Get prefixes. "+
			"If this method implements an interface, add a doc comment that includes \"implements\" (e.g. // %s implements Interface).",
		methodName, suffix, methodName,
	)
}

func hasImplementsComment(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.Contains(c.Text, "implements") || strings.Contains(c.Text, "Implements") {
			return true
		}
	}
	return false
}
