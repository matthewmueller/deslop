package noerrdiscard

import (
	"go/ast"
	"go/token"
	"go/types"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the noerrdiscard analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "noerrdiscard",
		Doc:  "reports discarded errors via _ assignment from function calls",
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
	reported := map[*ast.AssignStmt]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		switch node := n.(type) {
		case *ast.IfStmt:
			checkIfInit(pass, node, reported)
		case *ast.AssignStmt:
			if !reported[node] {
				checkAssign(pass, node)
			}
		}
		return true
	})
}

func checkAssign(pass *analysis.Pass, assign *ast.AssignStmt) {
	if !isDiscardingError(pass, assign) {
		return
	}
	pass.Reportf(assign.Pos(), "do not discard errors; handle the error or propagate it")
}

func checkIfInit(pass *analysis.Pass, ifStmt *ast.IfStmt, reported map[*ast.AssignStmt]bool) {
	assign, ok := ifStmt.Init.(*ast.AssignStmt)
	if !ok {
		return
	}
	reported[assign] = true
	if !isDiscardingError(pass, assign) {
		return
	}
	pass.Reportf(assign.Pos(), "do not discard errors; handle the error or propagate it")
}

func isDiscardingError(pass *analysis.Pass, assign *ast.AssignStmt) bool {
	if assign.Tok != token.ASSIGN && assign.Tok != token.DEFINE {
		return false
	}
	if len(assign.Rhs) != 1 {
		return false
	}
	if _, ok := assign.Rhs[0].(*ast.CallExpr); !ok {
		return false
	}
	// Last LHS must be blank identifier.
	last := assign.Lhs[len(assign.Lhs)-1]
	ident, ok := last.(*ast.Ident)
	if !ok || ident.Name != "_" {
		return false
	}
	return lastReturnIsError(pass, assign.Rhs[0])
}

func lastReturnIsError(pass *analysis.Pass, expr ast.Expr) bool {
	typ := pass.TypesInfo.TypeOf(expr)
	if typ == nil {
		return false
	}
	errIface := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	if types.Implements(typ, errIface) {
		return true
	}
	tuple, ok := typ.(*types.Tuple)
	if !ok || tuple.Len() == 0 {
		return false
	}
	return types.Implements(tuple.At(tuple.Len()-1).Type(), errIface)
}
