package cli

import "context"

type GetProject struct {
	Name string
}

type CLI struct{}

// Allowed: CLI command handler matching its *GetProject input struct.
func (c *CLI) GetProject(ctx context.Context, in *GetProject) error {
	return nil
}

// Still flagged: ordinary getter on *CLI without matching input struct.
func (c *CLI) GetConfig() string { // want "method GetConfig should be renamed to Config; avoid Get prefixes"
	return ""
}
