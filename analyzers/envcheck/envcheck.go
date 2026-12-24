package envcheck

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the envcheck analyzer.
func New() *analysis.Analyzer {
	a := &analysis.Analyzer{
		Name:     "envcheck",
		Doc:      "reports direct os.Getenv/os.LookupEnv calls; use internal/env instead",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	var includeTests bool
	a.Flags.BoolVar(&includeTests, "tests", false, "check test files too")
	a.Run = func(pass *analysis.Pass) (any, error) {
		return run(pass, includeTests)
	}
	return a
}

func run(pass *analysis.Pass, includeTests bool) (any, error) {
	if check.InPkg(pass.Pkg.Path(), "internal/env") || check.InScripts(pass.Pkg.Path()) {
		return nil, nil
	}

	skipped := check.Skip(pass, includeTests)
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
		if !ok || pkg != "os" || (name != "Getenv" && name != "LookupEnv") {
			return
		}
		if envVar, ok := stringLiteralArg(call); ok {
			pass.Reportf(call.Pos(), "do not use os.%s(%q) directly; load it via internal/env (github.com/caarlos0/env/v11)", name, envVar)
			return
		}
		pass.Reportf(call.Pos(), "do not use os.%s directly; load it via internal/env (github.com/caarlos0/env/v11)", name)
	})

	return nil, nil
}

func stringLiteralArg(call *ast.CallExpr) (string, bool) {
	if len(call.Args) == 0 {
		return "", false
	}
	lit, ok := call.Args[0].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil {
		return "", false
	}
	return val, true
}
