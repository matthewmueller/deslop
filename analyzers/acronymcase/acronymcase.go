package acronymcase

import (
	"go/ast"
	"go/types"
	"strings"
	"unicode"

	"github.com/matthewmueller/deslop/internal/check"
	"golang.org/x/tools/go/analysis"
)

// New returns the acronymcase analyzer.
func New() *analysis.Analyzer {
	return &analysis.Analyzer{
		Name: "acronymcase",
		Doc:  "reports all-caps acronyms in declarations (e.g. UserID, BaseURL); case acronyms like words (UserId, BaseUrl)",
		Run:  run,
	}
}

// Established short acronyms allowed in all caps.
var allowedAcronyms = map[string]bool{
	"CLI": true,
	"FS":  true,
	"DB":  true,
	"OS":  true,
	"IO":  true,
	"EOF": true,
	"OK":  true,
}

// Brand/compound names whose casing intentionally mixes an acronym with a suffix.
var allowedCompounds = []string{
	"SQLite",
}

func run(pass *analysis.Pass) (any, error) {
	if check.InPkg(pass.Pkg.Path(), "internal/env") {
		return nil, nil
	}

	skipped := check.Skip(pass, true)
	ifaceMethods := check.InterfaceMethods(pass)
	for _, f := range pass.Files {
		if skipped[pass.Fset.File(f.Pos())] {
			continue
		}
		checkFile(pass, f, ifaceMethods)
	}
	return nil, nil
}

func checkFile(pass *analysis.Pass, f *ast.File, ifaceMethods map[types.Type]map[string]bool) {
	for _, decl := range f.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			checkFunc(pass, d, ifaceMethods)
		case *ast.GenDecl:
			checkGenDecl(pass, d)
		}
	}
}

func checkFunc(pass *analysis.Pass, fn *ast.FuncDecl, ifaceMethods map[types.Type]map[string]bool) {
	if isStdlibMethod(fn.Name.Name) || hasImplementsComment(fn.Doc) {
		return
	}
	if recv := check.ReceiverType(pass, fn); recv != nil && ifaceMethods[recv][fn.Name.Name] {
		return
	}
	checkIdent(pass, fn.Name)
}

func checkGenDecl(pass *analysis.Pass, gen *ast.GenDecl) {
	for _, spec := range gen.Specs {
		switch s := spec.(type) {
		case *ast.TypeSpec:
			checkIdent(pass, s.Name)
			checkType(pass, s.Type)
		case *ast.ValueSpec:
			for _, name := range s.Names {
				checkIdent(pass, name)
			}
		}
	}
}

func checkType(pass *analysis.Pass, expr ast.Expr) {
	switch t := expr.(type) {
	case *ast.StructType:
		checkFields(pass, t.Fields, false)
	case *ast.InterfaceType:
		checkFields(pass, t.Methods, true)
	}
}

func checkFields(pass *analysis.Pass, list *ast.FieldList, skipStdlib bool) {
	if list == nil {
		return
	}
	for _, field := range list.List {
		for _, name := range field.Names {
			if skipStdlib && isStdlibMethod(name.Name) {
				continue
			}
			checkIdent(pass, name)
		}
	}
}

func checkIdent(pass *analysis.Pass, ident *ast.Ident) {
	name := ident.Name
	if name == "_" || isAllUpperSnake(name) {
		return
	}
	fixed, ok := suggestFix(name)
	if !ok {
		return
	}
	pass.Reportf(ident.Pos(), "case acronyms like words; rename %q to %q", name, fixed)
}

func suggestFix(name string) (string, bool) {
	runes := []rune(name)
	var out strings.Builder
	out.Grow(len(name))
	changed := false
	i := 0
	for i < len(runes) {
		if !isAsciiUpper(runes[i]) {
			out.WriteRune(runes[i])
			i++
			continue
		}
		end := i
		for end < len(runes) && isAsciiUpper(runes[end]) {
			end++
		}
		acrEnd := acronymEnd(runes, i, end)
		if acrEnd-i < 2 {
			out.WriteString(string(runes[i:end]))
			i = end
			continue
		}
		acr := string(runes[i:acrEnd])
		if allowedAcronyms[acr] || isAllowedCompound(string(runes[i:])) {
			out.WriteString(string(runes[i:end]))
			i = end
			continue
		}
		out.WriteRune(runes[i])
		out.WriteString(strings.ToLower(acr[1:]))
		out.WriteString(string(runes[acrEnd:end]))
		changed = true
		i = end
	}
	return out.String(), changed
}

func acronymEnd(runes []rune, start, end int) int {
	if end-start < 2 {
		return start
	}
	if end == len(runes) || runes[end] == '_' || unicode.IsDigit(runes[end]) {
		return end
	}
	// Pluralized acronyms like UserIDs or URLsMap.
	if runes[end] == 's' && (end+1 == len(runes) || runes[end+1] == '_' || isAsciiUpper(runes[end+1]) || unicode.IsDigit(runes[end+1])) {
		return end
	}
	// Lowercase letter follows: last uppercase letter starts the next word (e.g. MCPServer -> MCP + Server).
	return end - 1
}

func isAsciiUpper(r rune) bool {
	return r >= 'A' && r <= 'Z'
}

func isAllowedCompound(s string) bool {
	for _, prefix := range allowedCompounds {
		if strings.HasPrefix(s, prefix) {
			return true
		}
	}
	return false
}

func isAllUpperSnake(name string) bool {
	if !strings.Contains(name, "_") {
		return false
	}
	for _, r := range name {
		if unicode.IsLower(r) {
			return false
		}
	}
	return true
}

func isStdlibMethod(name string) bool {
	switch name {
	case "ServeHTTP", "MarshalJSON", "UnmarshalJSON", "MarshalXML", "UnmarshalXML":
		return true
	}
	return false
}

func hasImplementsComment(doc *ast.CommentGroup) bool {
	if doc == nil {
		return false
	}
	for _, c := range doc.List {
		if strings.Contains(c.Text, "implements") || strings.Contains(c.Text, "Implements") {
			return true
		}
	}
	return false
}
