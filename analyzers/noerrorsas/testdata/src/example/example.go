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
