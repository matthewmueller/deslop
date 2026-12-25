package check

import (
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"

	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/types/typeutil"
)

// IsGenerated reports whether f is a generated Go file.
func IsGenerated(f *ast.File) bool {
	if ast.IsGenerated(f) {
		return true
	}
	// Catch older generator banners placed after package/imports.
	limit := firstCodeDeclPos(f)
	for _, cg := range f.Comments {
		if cg.Pos() > limit {
			break
		}
		if hasGeneratedBanner(cg) {
			return true
		}
	}
	return false
}

func firstCodeDeclPos(f *ast.File) token.Pos {
	for _, d := range f.Decls {
		gen, ok := d.(*ast.GenDecl)
		if ok && gen.Tok == token.IMPORT {
			continue
		}
		return d.Pos()
	}
	return f.End()
}

func hasGeneratedBanner(cg *ast.CommentGroup) bool {
	for _, c := range cg.List {
		lower := strings.ToLower(c.Text)
		if strings.Contains(lower, "generated") && strings.Contains(lower, "do not edit") {
			return true
		}
	}
	return false
}

// Skip returns the set of files in pass to ignore: generated files and,
// when includeTests is false, *_test.go files and test-support files that import "testing".
func Skip(pass *analysis.Pass, includeTests bool) map[*token.File]bool {
	skipped := make(map[*token.File]bool)
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf == nil {
			continue
		}
		if IsGenerated(f) || (!includeTests && isTestFile(tf.Name(), f)) {
			skipped[tf] = true
		}
	}
	return skipped
}

func isTestFile(name string, f *ast.File) bool {
	if strings.HasSuffix(name, "_test.go") {
		return true
	}
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err == nil && path == "testing" {
			return true
		}
	}
	return false
}

// SkipNonTests returns the set of files in pass that are generated or not *_test.go files.
func SkipNonTests(pass *analysis.Pass) map[*token.File]bool {
	skipped := make(map[*token.File]bool)
	for _, f := range pass.Files {
		tf := pass.Fset.File(f.Pos())
		if tf == nil {
			continue
		}
		if IsGenerated(f) || !strings.HasSuffix(tf.Name(), "_test.go") {
			skipped[tf] = true
		}
	}
	return skipped
}

// Callee resolves a call expression to its package path and function or method name.
func Callee(pass *analysis.Pass, call *ast.CallExpr) (pkgPath, name string, ok bool) {
	fn, ok := typeutil.Callee(pass.TypesInfo, call).(*types.Func)
	if !ok || fn.Pkg() == nil {
		return "", "", false
	}
	return fn.Pkg().Path(), fn.Name(), true
}

// InPkg reports whether pkgPath equals subpkg or sits inside it on segment boundaries.
func InPkg(pkgPath, subpkg string) bool {
	return pkgPath == subpkg ||
		strings.HasSuffix(pkgPath, "/"+subpkg) ||
		strings.HasPrefix(pkgPath, subpkg+"/") ||
		strings.Contains(pkgPath, "/"+subpkg+"/")
}

// InterfaceMethods returns methods declared on interfaces explicitly asserted
// via compile-time checks (e.g. var _ SomeInterface = (*T)(nil)), keyed by
// dereferenced concrete type and method name.
func InterfaceMethods(pass *analysis.Pass) map[types.Type]map[string]bool {
	result := map[types.Type]map[string]bool{}
	for _, f := range pass.Files {
		for _, decl := range f.Decls {
			gen, ok := decl.(*ast.GenDecl)
			if !ok || gen.Tok != token.VAR {
				continue
			}
			collectInterfaceAsserts(pass, gen, result)
		}
	}
	return result
}

func collectInterfaceAsserts(pass *analysis.Pass, gen *ast.GenDecl, out map[types.Type]map[string]bool) {
	for _, spec := range gen.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok || vs.Type == nil || len(vs.Names) != 1 || vs.Names[0].Name != "_" || len(vs.Values) != 1 {
			continue
		}
		ifaceType := pass.TypesInfo.TypeOf(vs.Type)
		if ifaceType == nil {
			continue
		}
		iface, ok := ifaceType.Underlying().(*types.Interface)
		if !ok {
			continue
		}
		implType := derefType(pass.TypesInfo.TypeOf(vs.Values[0]))
		if implType == nil {
			continue
		}
		recordIfaceMethods(out, implType, iface)
	}
}

func recordIfaceMethods(out map[types.Type]map[string]bool, implType types.Type, iface *types.Interface) {
	methods := out[implType]
	if methods == nil {
		methods = map[string]bool{}
		out[implType] = methods
	}
	for m := range iface.Methods() {
		methods[m.Name()] = true
	}
}

func derefType(t types.Type) types.Type {
	if ptr, ok := t.(*types.Pointer); ok {
		return ptr.Elem()
	}
	return t
}

// ReceiverType returns the dereferenced receiver type of a method declaration.
func ReceiverType(pass *analysis.Pass, fn *ast.FuncDecl) types.Type {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return nil
	}
	return derefType(pass.TypesInfo.TypeOf(fn.Recv.List[0].Type))
}
