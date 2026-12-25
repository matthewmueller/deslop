package params

import "context"

func good(a, b, c, d int) {}

// context.Context does not count toward the parameter limit.
func goodWithContext(ctx context.Context, a, b, c, d int) {}

// Dependency-injection constructors are allowed to accept many parameters.
func New(a, b, c, d, e, f int) {}
func NewController(a, b, c, d, e int) {}
func Load(a, b, c, d, e int) {}

func bad(a, b, c, d, e int) {} // want "function bad has 5 parameters"
