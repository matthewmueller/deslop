package nogetter

import (
	"go/ast"
	"go/types"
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
	ifaceMethods := check.InterfaceMethods(pass)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		for _, decl := range f.Decls {
			checkDecl(pass, decl, ifaceMethods)
		}
	}
	return nil, nil
}

func checkDecl(pass *analysis.Pass, decl ast.Decl, ifaceMethods map[types.Type]map[string]bool) {
	switch d := decl.(type) {
	case *ast.FuncDecl:
		if d.Recv == nil || isCliCommand(pass, d) || implementsAssertedInterface(pass, d, ifaceMethods) {
			return
		}
		checkMethod(pass, d.Name, d.Doc)
	case *ast.GenDecl:
		checkInterfaceDecl(pass, d)
	}
}

func implementsAssertedInterface(pass *analysis.Pass, fn *ast.FuncDecl, ifaceMethods map[types.Type]map[string]bool) bool {
	recv := check.ReceiverType(pass, fn)
	if recv == nil {
		return false
	}
	return ifaceMethods[recv][fn.Name.Name]
}

// isCliCommand reports whether fn is an internal/cli subcommand handler whose
// input struct matches its method name (e.g. func (c *CLI) GetProject(ctx, in *GetProject)).
func isCliCommand(pass *analysis.Pass, fn *ast.FuncDecl) bool {
	if !check.InPkg(pass.Pkg.Path(), "internal/cli") || fn.Type.Params == nil {
		return false
	}
	for _, field := range fn.Type.Params.List {
		star, ok := field.Type.(*ast.StarExpr)
		if !ok {
			continue
		}
		if id, ok := star.X.(*ast.Ident); ok && id.Name == fn.Name.Name {
			return true
		}
	}
	return false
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
			"If this method implements an interface, add a compile-time check (var _ Interface = (*T)(nil)) or a doc comment that includes \"implements\".",
		methodName, suffix,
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
