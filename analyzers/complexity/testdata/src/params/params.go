package params

import "context"

func good(a, b, c, d int) {}

// context.Context does not count toward the parameter limit.
func goodWithContext(ctx context.Context, a, b, c, d int) {}

func bad(a, b, c, d, e int) {} // want "function bad has 5 parameters"
