package example

import (
	"errors"
	"io"
)

var errCustom = errors.New("custom")

func BadEqual(err error) bool {
	return err == io.EOF // want `use errors\.Is instead of comparing errors with ==`
}

func BadNotEqual(err error) bool {
	return err != errCustom // want `use errors\.Is instead of comparing errors with !=`
}

func GoodNil(err error) bool {
	return err == nil || nil != err
}

func GoodErrorsIs(err error) bool {
	return errors.Is(err, io.EOF)
}

type myError struct{}

func (e *myError) Error() string { return "my error" }

func (e *myError) Is(target error) bool {
	return target == errCustom
}
