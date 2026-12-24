package example

import "context"

func Bad() {
	_ = context.Background() // want `avoid context\.Background\(\) in core logic`
	_ = context.TODO()       // want `avoid context\.TODO\(\) in core logic`
}

func Good(ctx context.Context) context.Context {
	return ctx
}
