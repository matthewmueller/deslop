package contextfirst

import (
	"go/ast"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the contextfirst analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "contextfirst",
		Doc:  "reports exported functions/methods where context.Context is not the first parameter",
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
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Name == nil || !ast.IsExported(fn.Name.Name) {
			continue
		}
		checkFunc(pass, fn)
	}
}

func checkFunc(pass *analysis.Pass, fn *ast.FuncDecl) {
	params := fn.Type.Params
	if params == nil || len(params.List) == 0 {
		return
	}
	if isContextType(pass, params.List[0].Type) {
		return
	}
	for i := 1; i < len(params.List); i++ {
		if isContextType(pass, params.List[i].Type) {
			pass.Reportf(fn.Pos(), "context.Context should be the first parameter of %s", fn.Name.Name)
			return
		}
	}
}

func isContextType(pass *analysis.Pass, expr ast.Expr) bool {
	t := pass.TypesInfo.TypeOf(expr)
	return t != nil && t.String() == "context.Context"
}
