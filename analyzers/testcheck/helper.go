package testcheck

import (
	"go/ast"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// NewHelper reports test helpers that accept *testing.T instead of testing.TB
// or forget to call t.Helper().
func NewHelper() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "testhelper",
		Doc:  "reports test helpers that do not accept testing.TB or do not call t.Helper()",
		Run:  runHelper,
	}
}

func runHelper(pass *analysis.Pass) (any, error) {
	skipped := check.SkipNonTests(pass)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkHelperFile(pass, f)
	}
	return nil, nil
}

func checkHelperFile(pass *analysis.Pass, f *ast.File) {
	for _, decl := range f.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Recv != nil || fn.Body == nil || fn.Type.Params == nil {
			continue
		}
		if isTestEntrypoint(fn.Name.Name) {
			continue
		}
		checkHelperFunc(pass, fn)
	}
}

func isTestEntrypoint(name string) bool {
	return strings.HasPrefix(name, "Test") ||
		strings.HasPrefix(name, "Benchmark") ||
		strings.HasPrefix(name, "Fuzz") ||
		strings.HasPrefix(name, "Example")
}

func checkHelperFunc(pass *analysis.Pass, fn *ast.FuncDecl) {
	hasTestingParam := false
	for _, field := range fn.Type.Params.List {
		t := pass.TypesInfo.TypeOf(field.Type)
		if t == nil {
			continue
		}
		switch t.String() {
		case "*testing.T", "*testing.B", "*testing.F":
			hasTestingParam = true
			pass.Reportf(field.Type.Pos(), "test helper %s should accept testing.TB instead of %s", fn.Name.Name, t.String())
		case "testing.TB":
			hasTestingParam = true
		}
	}
	if hasTestingParam && !hasHelperCall(pass, fn.Body) {
		pass.Reportf(fn.Name.Pos(), "test helper %s should call t.Helper()", fn.Name.Name)
	}
}
