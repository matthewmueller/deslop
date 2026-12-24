package noerrorsas

import (
	"go/ast"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the noerrorsas analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "noerrorsas",
		Doc:      "reports calls to errors.As; use errors.AsType[T](err) instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, true)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		call := n.(*ast.CallExpr)
		if skipped[pass.Fset.File(call.Pos())] {
			return
		}
		pkg, name, ok := check.Callee(pass, call)
		if ok && pkg == "errors" && name == "As" {
			pass.Reportf(call.Pos(), "use errors.AsType[T](err) instead of errors.As")
		}
	})

	return nil, nil
}
