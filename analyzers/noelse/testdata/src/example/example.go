package example

func good(x int) string {
	if x > 0 {
		return "positive"
	}
	return "non-positive"
}

func bad(x int) string {
	if x > 0 {
		return "positive"
	} else { // want "avoid superfluous else block"
		return "non-positive"
	}
}

// Allowed: else if that returns.
func goodElseIf(x int) string {
	if x > 0 {
		return "positive"
	} else if x == 0 {
		return "zero"
	}
	return "negative"
}

// Allowed: short else-if keeping an if-init variable scoped to one block.
func goodScopedElseIf(fn func() (string, error)) (string, error) {
	var msg string
	if evt, err := fn(); err != nil {
		return "", err
	} else if evt != "" {
		msg = evt
	}
	return msg, nil
}

// Bad: else if that doesn't return after a returning if.
func badElseIf(x int) string {
	if x > 0 {
		return "positive"
	} else if x == 0 { // want "avoid superfluous else block"
		_ = "zero"
	}
	return "negative"
}

// Allowed: short symmetric non-terminating if/else.
func goodSymmetric(isHeader bool) string {
	var tag string
	if isHeader {
		tag = "th"
	} else {
		tag = "td"
	}
	return tag
}

// Bad: long non-returning else block (> 3 statements).
func badLongElse(flag bool) int {
	x := 0
	if flag {
		x = 1
	} else { // want `avoid long else blocks \(4 statements, max 3\)`
		x = 2
		x++
		x *= 2
		x -= 1
	}
	return x
}
