package complexity

import (
	"go/ast"
	"strings"
	"unicode"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

const defaultMaxParams = 4

// NewParams flags functions with too many parameters (excluding context.Context
// and dependency-injection constructors like New/New*/Load/Load*).
func NewParams() *analysis.Analyzer {
	a := &analysis.Analyzer{
		Name: "params",
		Doc:  "reports functions with too many parameters; keep state on the type that owns it, split the function, or group related inputs into a struct",
	}
	var maxParams int
	a.Flags.IntVar(&maxParams, "max", defaultMaxParams, "maximum allowed parameter count")
	a.Run = func(pass *analysis.Pass) (any, error) {
		return runParams(pass, maxParams)
	}
	return a
}

func runParams(pass *analysis.Pass, maxParams int) (any, error) {
	skipped := check.Skip(pass, true)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkParamsFile(pass, f, maxParams)
	}
	return nil, nil
}

func checkParamsFile(pass *analysis.Pass, f *ast.File, maxParams int) {
	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok || fn.Type.Params == nil {
			return true
		}
		// Allow large dependency-injection parameter lists in constructors.
		if fn.Recv == nil && isConstructor(fn.Name.Name) {
			return false
		}
		count := countParams(pass, fn.Type.Params)
		if count > maxParams {
			pass.Reportf(fn.Name.Pos(), "function %s has %d parameters (max %d); keep state on the type that owns it, split the function, or group related inputs into a struct", fn.Name.Name, count, maxParams)
		}
		return false
	})
}

func isConstructor(name string) bool {
	for _, prefix := range []string{"New", "Load", "Open", "Dial"} {
		rest, ok := strings.CutPrefix(name, prefix)
		if !ok {
			continue
		}
		if rest == "" || unicode.IsUpper(rune(rest[0])) {
			return true
		}
	}
	return false
}

func countParams(pass *analysis.Pass, params *ast.FieldList) int {
	count := 0
	for _, field := range params.List {
		if isIgnoredParamType(pass, field.Type) {
			continue
		}
		names := len(field.Names)
		if names == 0 {
			names = 1
		}
		count += names
	}
	return count
}

func isIgnoredParamType(pass *analysis.Pass, expr ast.Expr) bool {
	t := pass.TypesInfo.TypeOf(expr)
	if t == nil {
		return false
	}
	switch t.String() {
	case "context.Context", "testing.TB", "*testing.T", "*testing.B", "*testing.F":
		return true
	}
	return false
}
