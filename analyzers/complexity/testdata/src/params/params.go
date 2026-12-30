package params

import (
	"context"
	"testing"
)

func good(a, b, c, d int) {}

// context.Context and testing.TB do not count toward the parameter limit.
func goodWithContext(ctx context.Context, a, b, c, d int) {}
func goodWithTB(t testing.TB, a, b, c, d int)             {}

// Dependency-injection constructors are allowed to accept many parameters.
func New(a, b, c, d, e, f int) {}
func NewController(a, b, c, d, e int) {}
func Load(a, b, c, d, e int) {}
func Dial(a, b, c, d, e int) {}
func Open(a, b, c, d, e int) {}

func bad(a, b, c, d, e int) {} // want `function bad has 5 parameters \(max 4\); keep state on the type that owns it, split the function, or group related inputs into a struct`
