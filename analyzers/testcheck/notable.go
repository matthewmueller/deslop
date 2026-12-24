package testcheck

import (
	"go/ast"
	"go/types"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// NewNoTable reports table-driven tests.
func NewNoTable() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "notabletest",
		Doc:      "reports table-driven tests; inline assertions or break into separate TestX functions",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      runNoTable,
	}
}

func runNoTable(pass *analysis.Pass) (any, error) {
	skipped := check.SkipNonTests(pass)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.RangeStmt)(nil),
	}

	insp.WithStack(nodeFilter, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return false
		}
		rs := n.(*ast.RangeStmt)
		if skipped[pass.Fset.File(rs.Pos())] {
			return false
		}
		if !inTestFunc(stack) {
			return true
		}
		if isAnonStructCollection(pass, rs.X) || (isStructCollection(pass, rs.X) && hasTRun(pass, rs.Body)) {
			pass.Reportf(rs.Pos(), "avoid table-driven tests; instead either inline the assertions in a single test function or break into separate TestX functions if the cases are meaningfully different")
		}
		return true
	})

	return nil, nil
}

func inTestFunc(stack []ast.Node) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		fn, ok := stack[i].(*ast.FuncDecl)
		if !ok {
			continue
		}
		return fn.Recv == nil &&
			strings.HasPrefix(fn.Name.Name, "Test") &&
			fn.Name.Name != "TestMain"
	}
	return false
}

// hasTRun reports whether body directly invokes (*testing.T).Run (not inside a nested range or closure).
func hasTRun(pass *analysis.Pass, body *ast.BlockStmt) bool {
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		switch node := n.(type) {
		case *ast.RangeStmt, *ast.FuncLit:
			return false
		case *ast.CallExpr:
			pkg, name, ok := check.Callee(pass, node)
			if ok && pkg == "testing" && name == "Run" {
				found = true
				return false
			}
		}
		return true
	})
	return found
}

func collectionElem(pass *analysis.Pass, expr ast.Expr) types.Type {
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil {
		return nil
	}
	var elem types.Type
	switch u := t.Underlying().(type) {
	case *types.Slice:
		elem = u.Elem()
	case *types.Array:
		elem = u.Elem()
	case *types.Map:
		elem = u.Elem()
	default:
		return nil
	}
	if ptr, ok := elem.(*types.Pointer); ok {
		elem = ptr.Elem()
	}
	return elem
}

func isAnonStructCollection(pass *analysis.Pass, expr ast.Expr) bool {
	elem := collectionElem(pass, expr)
	if elem == nil {
		return false
	}
	s, ok := elem.(*types.Struct)
	return ok && s.NumFields() > 0
}

func isStructCollection(pass *analysis.Pass, expr ast.Expr) bool {
	elem := collectionElem(pass, expr)
	if elem == nil {
		return false
	}
	s, ok := elem.Underlying().(*types.Struct)
	return ok && s.NumFields() > 0
}
