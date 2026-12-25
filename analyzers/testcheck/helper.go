package testcheck

import (
	"go/ast"
	"go/types"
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
			if !needsConcreteTesting(pass, fn.Body, field.Names, t) {
				pass.Reportf(field.Type.Pos(), "test helper %s should accept testing.TB instead of %s", fn.Name.Name, t.String())
			}
		case "testing.TB":
			hasTestingParam = true
		}
	}
	if hasTestingParam && !hasHelperCall(pass, fn.Body) {
		pass.Reportf(fn.Name.Pos(), "test helper %s should call t.Helper()", fn.Name.Name)
	}
}

func needsConcreteTesting(pass *analysis.Pass, body *ast.BlockStmt, names []*ast.Ident, paramType types.Type) bool {
	tbType := testingTbType(paramType)
	if tbType == nil || len(names) == 0 {
		return false
	}
	objs := make(map[types.Object]bool, len(names))
	for _, name := range names {
		if obj := pass.TypesInfo.Defs[name]; obj != nil {
			objs[obj] = true
		}
	}
	if len(objs) == 0 {
		return false
	}
	concrete := false
	ast.Inspect(body, func(n ast.Node) bool {
		if concrete {
			return false
		}
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if usesAny(pass, x.X, objs) && !hasTbMethod(tbType, x.Sel.Name) {
				concrete = true
				return false
			}
		case *ast.CallExpr:
			if callNeedsConcrete(pass, x, objs, tbType) {
				concrete = true
				return false
			}
		}
		return true
	})
	return concrete
}

func testingTbType(t types.Type) types.Type {
	ptr, ok := t.(*types.Pointer)
	if !ok {
		return nil
	}
	named, ok := ptr.Elem().(*types.Named)
	if !ok || named.Obj().Pkg() == nil {
		return nil
	}
	tbObj := named.Obj().Pkg().Scope().Lookup("TB")
	if tbObj == nil {
		return nil
	}
	return tbObj.Type()
}

func usesAny(pass *analysis.Pass, expr ast.Expr, objs map[types.Object]bool) bool {
	id, ok := expr.(*ast.Ident)
	return ok && objs[pass.TypesInfo.Uses[id]]
}

func hasTbMethod(tbType types.Type, name string) bool {
	obj, _, _ := types.LookupFieldOrMethod(tbType, false, nil, name)
	return obj != nil
}

func callNeedsConcrete(pass *analysis.Pass, call *ast.CallExpr, objs map[types.Object]bool, tbType types.Type) bool {
	fnType := pass.TypesInfo.TypeOf(call.Fun)
	if fnType == nil {
		return false
	}
	sig, ok := fnType.Underlying().(*types.Signature)
	if !ok {
		return false
	}
	params := sig.Params()
	for i, arg := range call.Args {
		if !usesAny(pass, arg, objs) {
			continue
		}
		paramType := callParamType(params, sig.Variadic(), i)
		if paramType != nil && !types.AssignableTo(tbType, paramType) {
			return true
		}
	}
	return false
}

func callParamType(params *types.Tuple, variadic bool, idx int) types.Type {
	if params.Len() == 0 {
		return nil
	}
	if variadic && idx >= params.Len()-1 {
		slice, ok := params.At(params.Len() - 1).Type().(*types.Slice)
		if !ok {
			return nil
		}
		return slice.Elem()
	}
	if idx >= params.Len() {
		return nil
	}
	return params.At(idx).Type()
}
