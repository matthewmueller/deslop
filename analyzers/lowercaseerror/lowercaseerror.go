package lowercaseerror

import (
	"go/ast"
	"go/token"
	"strconv"
	"unicode"
	"unicode/utf8"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the lowercaseerror analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "lowercaseerror",
		Doc:  "reports error strings that start with uppercase",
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
	ast.Inspect(f, func(n ast.Node) bool {
		call, ok := n.(*ast.CallExpr)
		if !ok || len(call.Args) == 0 {
			return true
		}
		if !isErrorCall(pass, call) {
			return true
		}
		lit, ok := call.Args[0].(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		content, err := strconv.Unquote(lit.Value)
		if err != nil || content == "" {
			return true
		}
		firstRune, _ := utf8.DecodeRuneInString(content)
		if unicode.IsUpper(firstRune) {
			pass.Reportf(lit.Pos(), "error strings should start with lowercase; got %s", lit.Value)
		}
		return true
	})
}

func isErrorCall(pass *analysis.Pass, call *ast.CallExpr) bool {
	pkg, name, ok := check.Callee(pass, call)
	if !ok {
		return false
	}
	return (pkg == "fmt" && name == "Errorf") || (pkg == "errors" && name == "New")
}
