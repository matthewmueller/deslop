package noglobals

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the noglobals analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "noglobals",
		Doc:  "reports exported package-level var declarations; use constructor injection instead",
		Run:  run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, false)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkFile(pass, f)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, f *ast.File) {
	for _, decl := range f.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			continue
		}
		checkVarDecl(pass, gen)
	}
}

func checkVarDecl(pass *analysis.Pass, gen *ast.GenDecl) {
	for _, spec := range gen.Specs {
		vs := spec.(*ast.ValueSpec)
		if hasEmbedDirective(gen.Doc) || hasEmbedDirective(vs.Doc) {
			continue
		}
		for _, ident := range vs.Names {
			if isAllowed(pass, ident) {
				continue
			}
			pass.Reportf(ident.Pos(), "avoid package-level var %q; use constructor injection instead", ident.Name)
		}
	}
}

func hasEmbedDirective(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.HasPrefix(c.Text, "//go:embed ") {
			return true
		}
	}
	return false
}

func isAllowed(pass *analysis.Pass, ident *ast.Ident) bool {
	if ident.Name == "_" || !ast.IsExported(ident.Name) {
		return true
	}
	obj := pass.TypesInfo.Defs[ident]
	if obj == nil {
		return false
	}
	// Allow error sentinels (e.g. var ErrNotFound = errors.New(...)).
	return types.Identical(obj.Type(), types.Universe.Lookup("error").Type())
}
