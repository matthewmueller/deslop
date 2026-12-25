package complexity

import (
	"go/ast"
	"strings"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

const (
	defaultMaxNameLength     = 30
	defaultMaxTestNameLength = 45
)

// NewNaming flags functions with names exceeding a length threshold.
func NewNaming() *analysis.Analyzer {
	a := &analysis.Analyzer{
		Name: "funcnaming",
		Doc:  "reports functions with names that are too long",
	}
	var maxNameLength int
	var maxTestNameLength int
	a.Flags.IntVar(&maxNameLength, "max", defaultMaxNameLength, "maximum allowed function name length")
	a.Flags.IntVar(&maxTestNameLength, "testmax", defaultMaxTestNameLength, "maximum allowed test function name length")
	a.Run = func(pass *analysis.Pass) (any, error) {
		return runNaming(pass, maxNameLength, maxTestNameLength)
	}
	return a
}

func runNaming(pass *analysis.Pass, maxNameLength, maxTestNameLength int) (any, error) {
	skipped := check.Skip(pass, true)
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if skipped[tf] {
			continue
		}
		testLimit := maxNameLength
		if tf != nil && strings.HasSuffix(tf.Name(), "_test.go") {
			testLimit = maxTestNameLength
		}
		checkNamingFile(pass, f, maxNameLength, testLimit)
	}
	return nil, nil
}

func checkNamingFile(pass *analysis.Pass, f *ast.File, maxLen, testLimit int) {
	ast.Inspect(f, func(n ast.Node) bool {
		fn, ok := n.(*ast.FuncDecl)
		if !ok {
			return true
		}
		name := fn.Name.Name
		limit := maxLen
		if fn.Recv == nil && isTestFunc(name) {
			limit = testLimit
		}
		if len(name) > limit {
			pass.Reportf(fn.Name.Pos(), "function name %q is %d characters (max %d); use a shorter name", name, len(name), limit)
		}
		return false
	})
}

func isTestFunc(name string) bool {
	return strings.HasPrefix(name, "Test") ||
		strings.HasPrefix(name, "Benchmark") ||
		strings.HasPrefix(name, "Fuzz") ||
		strings.HasPrefix(name, "Example")
}
