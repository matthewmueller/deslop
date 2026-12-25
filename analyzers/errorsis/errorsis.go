package errorsis

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the errorsis analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "errorsis",
		Doc:      "reports direct equality comparisons between errors; use errors.Is instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	skipped := check.Skip(pass, true)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)
	errIface := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)

	nodeFilter := []ast.Node{
		(*ast.BinaryExpr)(nil),
	}

	insp.WithStack(nodeFilter, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return false
		}
		if skipped[pass.Fset.File(n.Pos())] {
			return false
		}
		bin := n.(*ast.BinaryExpr)
		if bin.Op != token.EQL && bin.Op != token.NEQ {
			return true
		}
		if isInsideIsMethod(pass, stack, errIface) {
			return true
		}
		if isErrorExpr(pass, bin.X, errIface) && isErrorExpr(pass, bin.Y, errIface) {
			pass.Reportf(bin.Pos(), "use errors.Is instead of comparing errors with %s", bin.Op)
		}
		return true
	})

	return nil, nil
}

func isErrorExpr(pass *analysis.Pass, expr ast.Expr, errIface *types.Interface) bool {
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil || t == types.Typ[types.UntypedNil] {
		return false
	}
	return types.Implements(t, errIface)
}

func isInsideIsMethod(pass *analysis.Pass, stack []ast.Node, errIface *types.Interface) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		fn, ok := stack[i].(*ast.FuncDecl)
		if !ok {
			continue
		}
		if fn.Recv == nil || fn.Name.Name != "Is" {
			return false
		}
		sig, ok := pass.TypesInfo.TypeOf(fn.Name).(*types.Signature)
		if !ok || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
			return false
		}
		return types.Implements(sig.Params().At(0).Type(), errIface)
	}
	return false
}
