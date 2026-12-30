package errwrap

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
	"strconv"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the errwrap analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "errwrap",
		Doc:  "reports fmt.Errorf calls that pass an error without wrapping with %w",
		Run:  run,
	}
}

func run(pass *analysis.Pass) (any, error) {
	errIface := types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	skipped := check.Skip(pass, true)

	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkFile(pass, f, errIface)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, f *ast.File, errIface *types.Interface) {
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) < 2 {
			return true
		}
		pkg, name, ok := check.Callee(pass, call)
		if !ok || pkg != "fmt" || name != "Errorf" {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		format, err := strconv.Unquote(lit.Value)
		if err != nil || strings.Contains(format, "%w") {
			return true
		}
		if hasErrorArg(pass, call.Args[1:], errIface) {
			pass.Reportf(call.Pos(), "use %%w in fmt.Errorf to wrap errors instead of %%v or %%s (or use err.Error() if intentionally not wrapping)")
		}
		return true
	})
}

func hasErrorArg(pass *analysis.Pass, args []ast.Expr, errIface *types.Interface) bool {
	return slices.ContainsFunc(args, func(expr ast.Expr) bool {
		t := pass.TypesInfo.TypeOf(expr)
		if t == nil {
			return false
		}
		return types.Implements(t, errIface)
	})
}
