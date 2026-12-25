package noerrorsas

import (
	"go/ast"
	"go/types"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the noerrorsas analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "noerrorsas",
		Doc:      "reports calls to errors.As and error type assertions; use errors.AsType[T](err) instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, true)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	errType := types.Universe.Lookup("error").Type()
	errIface := errType.Underlying().(*types.Interface)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
		(*ast.TypeAssertExpr)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		if skipped[pass.Fset.File(n.Pos())] {
			return
		}
		switch node := n.(type) {
		case *ast.CallExpr:
			pkg, name, ok := check.Callee(pass, node)
			if ok && pkg == "errors" && name == "As" {
				pass.Reportf(node.Pos(), "use errors.AsType[T](err) instead of errors.As")
			}
		case *ast.TypeAssertExpr:
			if node.Type == nil {
				return
			}
			srcType := pass.TypesInfo.TypeOf(node.X)
			dstType := pass.TypesInfo.TypeOf(node.Type)
			if srcType == nil || dstType == nil {
				return
			}
			if !types.Implements(srcType, errIface) || !types.Implements(dstType, errIface) {
				return
			}
			if types.Identical(dstType, errType) {
				return
			}
			pass.Reportf(node.Pos(), "use errors.AsType[T](err) instead of type asserting an error")
		}
	})

	return nil, nil
}
