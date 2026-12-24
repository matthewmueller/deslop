package testcheck

import (
	"go/ast"
	"strconv"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// NewIsCheck reports direct t.Fatal/t.Error calls and testify imports in tests.
func NewIsCheck() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name:     "ischeck",
		Doc:      "reports direct t.Fatal/t.Error calls and testify imports in tests; use github.com/matryer/is instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
		Run:      runIsCheck,
	}
}

func runIsCheck(pass *analysis.Pass) (any, error) {
	skippedGenerated := check.Skip(pass, true)
	skippedNonTests := check.SkipNonTests(pass)

	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.CallExpr)(nil),
		(*ast.ImportSpec)(nil),
	}

	insp.WithStack(nodeFilter, func(n ast.Node, push bool, stack []ast.Node) bool {
		if !push {
			return false
		}
		tf := pass.Fset.File(n.Pos())
		switch node := n.(type) {
		case *ast.ImportSpec:
			if skippedGenerated[tf] {
				return false
			}
			checkTestifyImport(pass, node)
		case *ast.CallExpr:
			if skippedNonTests[tf] {
				return false
			}
			checkTestingCall(pass, node, stack)
		}
		return true
	})

	return nil, nil
}

func checkTestifyImport(pass *analysis.Pass, spec *ast.ImportSpec) {
	path, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return
	}
	if path == "github.com/stretchr/testify" || strings.HasPrefix(path, "github.com/stretchr/testify/") {
		pass.Reportf(spec.Pos(), "do not use %q; use github.com/matryer/is instead", path)
	}
}

func checkTestingCall(pass *analysis.Pass, call *ast.CallExpr, stack []ast.Node) {
	pkg, name, ok := check.Callee(pass, call)
	if !ok || pkg != "testing" || !isFlaggedMethod(name) {
		return
	}
	if isInHelper(pass, stack) {
		return
	}
	pass.Reportf(call.Pos(), "avoid %s for assertions; use github.com/matryer/is instead", formatCall(call, name))
}

func isFlaggedMethod(name string) bool {
	switch name {
	case "Fatal", "Fatalf", "Error", "Errorf":
		return true
	}
	return false
}

func formatCall(call *ast.CallExpr, name string) string {
	if sel, ok := call.Fun.(*ast.SelectorExpr); ok {
		if ident, ok := sel.X.(*ast.Ident); ok {
			return ident.Name + "." + name
		}
	}
	return "testing." + name
}

// isInHelper reports whether the innermost enclosing function calls testing.TB.Helper.
func isInHelper(pass *analysis.Pass, stack []ast.Node) bool {
	for i := len(stack) - 2; i >= 0; i-- {
		switch fn := stack[i].(type) {
		case *ast.FuncDecl:
			return hasHelperCall(pass, fn.Body)
		case *ast.FuncLit:
			return hasHelperCall(pass, fn.Body)
		}
	}
	return false
}

func hasHelperCall(pass *analysis.Pass, body *ast.BlockStmt) bool {
	if body == nil {
		return false
	}
	for _, stmt := range body.List {
		exprStmt, ok := stmt.(*ast.ExprStmt)
		if !ok {
			continue
		}
		call, ok := exprStmt.X.(*ast.CallExpr)
		if !ok {
			continue
		}
		pkg, name, ok := check.Callee(pass, call)
		if ok && pkg == "testing" && name == "Helper" {
			return true
		}
	}
	return false
}
