package cli

import (
	"cmp"
	"context"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/livebud/cli"
	"golang.org/x/tools/go/analysis"
	"golang.org/x/tools/go/analysis/checker"
	"golang.org/x/tools/go/packages"
)

// CLI runs deslop analyzers from the command line.
type CLI struct {
	Version   string
	Analyzers []*analysis.Analyzer
	Stdout    io.Writer
	Stderr    io.Writer
}

type options struct {
	version  bool
	list     bool
	json     bool
	only     []string
	skip     []string
	packages []string
}

type finding struct {
	file     string
	line     int
	col      int
	analyzer string
	message  string
}

// Run parses args and executes deslop, returning the process exit code.
func (c *CLI) Run(ctx context.Context, args []string) int {
	var opts options
	exitCode := 0

	cmd := cli.New("deslop", "opinionated Go linter enforcing writing-go conventions").Writer(c.Stderr)
	cmd.Flag("version", "print version and exit").Short('v').Bool(&opts.version).Default(false)
	cmd.Flag("list", "list available analyzers and exit").Bool(&opts.list).Default(false)
	cmd.Flag("only", "analyzers to run").Strings(&opts.only).Default()
	cmd.Flag("skip", "analyzers to skip").Strings(&opts.skip).Default()
	cmd.Flag("json", "emit JSON output").Bool(&opts.json).Default(false)
	cmd.Args("packages", "package patterns to lint").Strings(&opts.packages).Default("./...")
	cmd.Run(func(ctx context.Context) error {
		if opts.version {
			fmt.Fprintln(c.Stdout, c.Version)
			return nil
		}
		if opts.list {
			c.printAnalyzers()
			return nil
		}
		selected, err := c.selectAnalyzers(opts.only, opts.skip)
		if err != nil {
			return err
		}
		exitCode = c.analyze(ctx, selected, opts.packages, opts.json)
		return nil
	})

	if err := cmd.Parse(ctx, args...); err != nil {
		fmt.Fprintf(c.Stderr, "deslop: %v\n", err)
		return 1
	}
	return exitCode
}

func (c *CLI) printAnalyzers() {
	tw := tabwriter.NewWriter(c.Stdout, 0, 0, 2, ' ', 0)
	sorted := slices.Clone(c.Analyzers)
	slices.SortFunc(sorted, func(a, b *analysis.Analyzer) int {
		return cmp.Compare(a.Name, b.Name)
	})
	for _, a := range sorted {
		doc, _, _ := strings.Cut(a.Doc, "\n")
		fmt.Fprintf(tw, "%s\t%s\n", a.Name, doc)
	}
	tw.Flush()
}

func (c *CLI) selectAnalyzers(only, skip []string) ([]*analysis.Analyzer, error) {
	byName := make(map[string]*analysis.Analyzer, len(c.Analyzers))
	for _, a := range c.Analyzers {
		byName[a.Name] = a
	}
	onlySet, err := parseNameList(only, byName)
	if err != nil {
		return nil, err
	}
	skipSet, err := parseNameList(skip, byName)
	if err != nil {
		return nil, err
	}
	var out []*analysis.Analyzer
	for _, a := range c.Analyzers {
		if len(onlySet) > 0 && !onlySet[a.Name] {
			continue
		}
		if skipSet[a.Name] {
			continue
		}
		out = append(out, a)
	}
	return out, nil
}

func parseNameList(values []string, valid map[string]*analysis.Analyzer) (map[string]bool, error) {
	result := make(map[string]bool)
	for _, raw := range values {
		for part := range strings.SplitSeq(raw, ",") {
			name := strings.TrimSpace(part)
			if name == "" {
				continue
			}
			if valid[name] == nil {
				return nil, fmt.Errorf("unknown analyzer %q (run deslop --list to see available analyzers)", name)
			}
			result[name] = true
		}
	}
	return result, nil
}

func (c *CLI) analyze(ctx context.Context, analyzers []*analysis.Analyzer, patterns []string, asJson bool) int {
	cfg := &packages.Config{
		Context: ctx,
		Mode:    packages.LoadAllSyntax,
		Tests:   true,
	}
	pkgs, err := packages.Load(cfg, patterns...)
	if err != nil {
		fmt.Fprintf(c.Stderr, "deslop: %v\n", err)
		return 1
	}
	if hasLoadErrors(pkgs, c.Stderr) {
		return 1
	}
	pkgs = filterPackages(pkgs)
	if len(pkgs) == 0 {
		return 0
	}
	graph, err := checker.Analyze(analyzers, pkgs, nil)
	if err != nil {
		fmt.Fprintf(c.Stderr, "deslop: %v\n", err)
		return 1
	}
	return c.report(graph, asJson)
}

func hasLoadErrors(pkgs []*packages.Package, stderr io.Writer) bool {
	failed := false
	packages.Visit(pkgs, nil, func(p *packages.Package) {
		for _, err := range p.Errors {
			fmt.Fprintln(stderr, err)
			failed = true
		}
	})
	return failed
}

func filterPackages(pkgs []*packages.Package) []*packages.Package {
	var out []*packages.Package
	for _, p := range pkgs {
		if len(p.Syntax) == 0 {
			continue
		}
		if p.Name == "main" && strings.HasSuffix(p.PkgPath, ".test") {
			continue
		}
		out = append(out, p)
	}
	return out
}

func (c *CLI) report(graph *checker.Graph, asJson bool) int {
	for _, act := range graph.Roots {
		if act.Err != nil {
			fmt.Fprintf(c.Stderr, "deslop: %s: %v\n", act.Analyzer.Name, act.Err)
			return 1
		}
	}
	if asJson {
		if err := graph.PrintJSON(c.Stdout); err != nil {
			fmt.Fprintf(c.Stderr, "deslop: %v\n", err)
			return 1
		}
		return exitCodeFor(graph)
	}
	findings := collectFindings(graph)
	if len(findings) == 0 {
		return 0
	}
	for _, f := range findings {
		fmt.Fprintf(c.Stderr, "%s:%d:%d: [%s] %s\n", f.file, f.line, f.col, f.analyzer, f.message)
	}
	return 3
}

func exitCodeFor(graph *checker.Graph) int {
	for _, act := range graph.Roots {
		if len(act.Diagnostics) > 0 {
			return 3
		}
	}
	return 0
}

func collectFindings(graph *checker.Graph) []finding {
	wd, err := os.Getwd()
	if err != nil {
		wd = ""
	}
	seen := make(map[finding]bool)
	var findings []finding
	for _, act := range graph.Roots {
		for _, diag := range act.Diagnostics {
			pos := act.Package.Fset.Position(diag.Pos)
			f := finding{
				file:     displayPath(wd, pos.Filename),
				line:     pos.Line,
				col:      pos.Column,
				analyzer: act.Analyzer.Name,
				message:  diag.Message,
			}
			if seen[f] {
				continue
			}
			seen[f] = true
			findings = append(findings, f)
		}
	}
	slices.SortFunc(findings, compareFinding)
	return findings
}

func displayPath(wd, filename string) string {
	if wd == "" {
		return filename
	}
	rel, err := filepath.Rel(wd, filename)
	if err != nil || strings.HasPrefix(rel, "..") {
		return filename
	}
	return rel
}

func compareFinding(a, b finding) int {
	if c := cmp.Compare(a.file, b.file); c != 0 {
		return c
	}
	if c := cmp.Compare(a.line, b.line); c != 0 {
		return c
	}
	if c := cmp.Compare(a.col, b.col); c != 0 {
		return c
	}
	if c := cmp.Compare(a.analyzer, b.analyzer); c != 0 {
		return c
	}
	return cmp.Compare(a.message, b.message)
}
