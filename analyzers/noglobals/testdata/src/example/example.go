package example

import (
	_ "embed"
	"errors"
)

// Allowed: Err* error sentinels
var ErrNotFound = errors.New("not found")

// Allowed: compile-time interface check
var _ error = (*myError)(nil)

// Allowed: go:embed variables
//go:embed data.txt
var Embedded string

type myError struct{}

func (e *myError) Error() string { return "" }

// Allowed: constants
const defaultPort = 8080

// Allowed: unexported vars
var db = connect()
var client any
var config = &myError{}
var lookup = map[string]bool{"a": true}

func connect() any { return nil }

// Not allowed: exported vars (not error sentinels)
var ErrCount = 0           // want `avoid package-level var "ErrCount"`
var DB = connect()         // want `avoid package-level var "DB"`
var DefaultClient = "http" // want `avoid package-level var "DefaultClient"`
