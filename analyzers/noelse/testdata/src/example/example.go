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

// Bad: else if that doesn't return after a returning if.
func badElseIf(x int) string {
	if x > 0 {
		return "positive"
	} else if x == 0 { // want "avoid superfluous else block"
		_ = "zero"
	}
	return "negative"
}

// Allowed: symmetric non-terminating if/else.
func goodSymmetric(isHeader bool) string {
	var tag string
	if isHeader {
		tag = "th"
	} else {
		tag = "td"
	}
	return tag
}
