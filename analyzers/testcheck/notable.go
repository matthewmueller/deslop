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
		fn := enclosingTestFunc(stack)
		if fn == nil {
			return true
		}
		if isAnonStructLiteral(pass, rs.X, fn.Body) || (isStructCollection(pass, rs.X) && hasTRun(pass, rs.Body)) {
			pass.Reportf(rs.Pos(), "avoid table-driven tests; instead either inline the assertions in a single test function or break into separate TestX functions if the cases are meaningfully different")
		}
		return true
	})

	return nil, nil
}

func enclosingTestFunc(stack []ast.Node) *ast.FuncDecl {
	for i := len(stack) - 2; i >= 0; i-- {
		fn, ok := stack[i].(*ast.FuncDecl)
		if !ok {
			continue
		}
		if fn.Recv == nil && strings.HasPrefix(fn.Name.Name, "Test") && fn.Name.Name != "TestMain" {
			return fn
		}
		return nil
	}
	return nil
}

// isAnonStructLiteral reports whether expr is an inline composite literal or
// local variable initialized to a composite literal of non-empty anonymous structs.
// This avoids flagging ranges over decoded JSON response fields like events.Data.
func isAnonStructLiteral(pass *analysis.Pass, expr ast.Expr, body *ast.BlockStmt) bool {
	if !isAnonStructCollection(pass, expr) {
		return false
	}
	switch x := expr.(type) {
	case *ast.CompositeLit:
		return true
	case *ast.Ident:
		return assignedCompositeLit(pass, x, body)
	}
	return false
}

func assignedCompositeLit(pass *analysis.Pass, ident *ast.Ident, body *ast.BlockStmt) bool {
	target := pass.TypesInfo.Uses[ident]
	if target == nil || body == nil {
		return false
	}
	found := false
	ast.Inspect(body, func(n ast.Node) bool {
		if found || n == nil {
			return false
		}
		switch s := n.(type) {
		case *ast.AssignStmt:
			if assignsLitTo(pass, s.Lhs, s.Rhs, target) {
				found = true
			}
		case *ast.ValueSpec:
			if specAssignsLitTo(pass, s, target) {
				found = true
			}
		}
		return !found
	})
	return found
}

func assignsLitTo(pass *analysis.Pass, lhs, rhs []ast.Expr, target types.Object) bool {
	for i, l := range lhs {
		id, ok := l.(*ast.Ident)
		if !ok || pass.TypesInfo.ObjectOf(id) != target || i >= len(rhs) {
			continue
		}
		if _, ok := rhs[i].(*ast.CompositeLit); ok {
			return true
		}
	}
	return false
}

func specAssignsLitTo(pass *analysis.Pass, spec *ast.ValueSpec, target types.Object) bool {
	for i, id := range spec.Names {
		if pass.TypesInfo.ObjectOf(id) != target || i >= len(spec.Values) {
			continue
		}
		if _, ok := spec.Values[i].(*ast.CompositeLit); ok {
			return true
		}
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
