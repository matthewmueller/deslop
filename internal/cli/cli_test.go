package cli_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/matthewmueller/deslop/analyzers/acronymcase"
	"github.com/matthewmueller/deslop/analyzers/errpath"
	"github.com/matthewmueller/deslop/internal/cli"
	"golang.org/x/tools/go/analysis"
)

func newTestCli(t testing.TB) (*cli.CLI, *bytes.Buffer, *bytes.Buffer) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	c := &cli.CLI{
		Version: "v1.2.3",
		Analyzers: []*analysis.Analyzer{
			errpath.New(),
			acronymcase.New(),
		},
		Stdout: &stdout,
		Stderr: &stderr,
	}
	return c, &stdout, &stderr
}

func equal[T comparable](t testing.TB, got, want T) {
	t.Helper()
	if got != want {
		t.Fatalf("got %v, want %v", got, want)
	}
}

func contains(t testing.TB, s, substr string) {
	t.Helper()
	if !strings.Contains(s, substr) {
		t.Fatalf("expected %q to contain %q", s, substr)
	}
}

func TestVersionFlags(t *testing.T) {
	c, stdout, _ := newTestCli(t)
	equal(t, c.Run(t.Context(), []string{"-v"}), 0)
	equal(t, strings.TrimSpace(stdout.String()), "v1.2.3")

	stdout.Reset()
	equal(t, c.Run(t.Context(), []string{"--version"}), 0)
	equal(t, strings.TrimSpace(stdout.String()), "v1.2.3")
}

func TestListFlag(t *testing.T) {
	c, stdout, _ := newTestCli(t)
	equal(t, c.Run(t.Context(), []string{"--list"}), 0)
	contains(t, stdout.String(), "acronymcase")
	contains(t, stdout.String(), "errpath")
}

func TestHelpFlag(t *testing.T) {
	c, _, stderr := newTestCli(t)
	equal(t, c.Run(t.Context(), []string{"-h"}), 0)
	contains(t, stderr.String(), "deslop")
}

func TestUnknownAnalyzer(t *testing.T) {
	c, _, stderr := newTestCli(t)
	equal(t, c.Run(t.Context(), []string{"--only", "nope", "."}), 1)
	contains(t, stderr.String(), `unknown analyzer "nope"`)
}
