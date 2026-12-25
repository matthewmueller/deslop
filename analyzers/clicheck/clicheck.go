package clicheck

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/passes/inspect"
	"golang.org/x/tools/go/ast/inspector"
)

// New returns the clicheck analyzer.
func New() *analysis.Analyzer {
	a := &analysis.Analyzer{
		Name:     "clicheck",
		Doc:      "reports direct os.Args access and flag parsing outside internal/cli",
		Requires: []*analysis.Analyzer{inspect.Analyzer},
	}
	var includeTests bool
	a.Flags.BoolVar(&includeTests, "tests", false, "check test files too")
	a.Run = func(pass *analysis.Pass) (any, error) {
		return run(pass, includeTests)
	}
	return a
}

func isFlaggedImport(path string) bool {
	switch path {
	case "flag",
		"github.com/spf13/cobra",
		"github.com/spf13/pflag",
		"github.com/urfave/cli",
		"github.com/urfave/cli/v2",
		"github.com/urfave/cli/v3":
		return true
	}
	return false
}

func run(pass *analysis.Pass, includeTests bool) (any, error) {
	if check.InPkg(pass.Pkg.Path(), "internal/cli") {
		return nil, nil
	}

	isMain := pass.Pkg.Name() == "main"
	skipped := check.Skip(pass, includeTests)
	goldenFiles := goldenFlagFiles(pass)
	insp := pass.ResultOf[inspect.Analyzer].(*inspector.Inspector)

	nodeFilter := []ast.Node{
		(*ast.Ident)(nil),
		(*ast.ImportSpec)(nil),
	}

	insp.Preorder(nodeFilter, func(n ast.Node) {
		tf := pass.Fset.File(n.Pos())
		if skipped[tf] {
			return
		}
		switch node := n.(type) {
		case *ast.Ident:
			// main.go legitimately passes os.Args[1:] into cli.Parse.
			if isMain {
				return
			}
			checkOsArgs(pass, node)
		case *ast.ImportSpec:
			checkImport(pass, node, goldenFiles[tf])
		}
	})

	return nil, nil
}

func checkOsArgs(pass *analysis.Pass, ident *ast.Ident) {
	v, ok := pass.TypesInfo.Uses[ident].(*types.Var)
	if !ok || v.IsField() || v.Pkg() == nil {
		return
	}
	if v.Pkg().Path() == "os" && v.Name() == "Args" {
		pass.Reportf(ident.Pos(), "do not access os.Args directly; use internal/cli (github.com/livebud/cli) instead")
	}
}

func checkImport(pass *analysis.Pass, spec *ast.ImportSpec, isGoldenFlag bool) {
	path, err := strconv.Unquote(spec.Path.Value)
	if err != nil {
		return
	}
	if path == "flag" && isGoldenFlag {
		return
	}
	if isFlaggedImport(path) {
		pass.Reportf(spec.Pos(), "do not use the %q package directly; use internal/cli (github.com/livebud/cli) instead", path)
	}
}

// goldenFlagFiles returns files whose only use of the "flag" package is
// defining a golden-test -update flag (flag.Bool("update", ...) or flag.BoolVar(..., "update", ...)).
func goldenFlagFiles(pass *analysis.Pass) map[*token.File]bool {
	result := map[*token.File]bool{}
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf != nil && onlyUpdateFlag(pass, f) {
			result[tf] = true
		}
	}
	return result
}

func onlyUpdateFlag(pass *analysis.Pass, f *ast.File) bool {
	hasUpdate := false
	hasOther := false
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok {
			return true
		}
		pkg, name, ok := check.Callee(pass, call)
		if !ok || pkg != "flag" {
			return true
		}
		if isUpdateFlagCall(name, call.Args) {
			hasUpdate = true
			return true
		}
		hasOther = true
		return false
	})
	return hasUpdate && !hasOther
}

func isUpdateFlagCall(name string, args []ast.Expr) bool {
	argIdx := -1
	switch name {
	case "Bool":
		argIdx = 0
	case "BoolVar":
		argIdx = 1
	default:
		return false
	}
	if len(args) <= argIdx {
		return false
	}
	lit, ok := args[argIdx].(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return false
	}
	val, err := strconv.Unquote(lit.Value)
	return err == nil && val == "update"
}
