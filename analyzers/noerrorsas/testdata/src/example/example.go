package example

import (
	"errors"
	"os"
)

func Bad(err error) bool {
	var pe *os.PathError
	return errors.As(err, &pe) // want `use errors\.AsType\[T\]\(err\) instead of errors\.As`
}

func Good(err error) bool {
	_, ok := errors.AsType[*os.PathError](err)
	return ok
}

func BadAssert(err error) bool {
	_, ok := err.(*os.PathError) // want `use errors\.AsType\[T\]\(err\) instead of type asserting an error`
	return ok
}

func GoodNonErrorAssert(err error) bool {
	_, ok := err.(interface{ Temporary() bool })
	return ok
}

func GoodAnyToError(v any) bool {
	_, ok := v.(error)
	return ok
}
