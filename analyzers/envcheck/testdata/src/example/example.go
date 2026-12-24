package example

import (
	"os"
	stdos "os"
)

type fakeOS struct{}

func (fakeOS) Getenv(string) string { return "" }

func Bad(key string) {
	os.Getenv("FOO")        // want `do not use os\.Getenv\("FOO"\) directly`
	os.LookupEnv("BAR")     // want `do not use os\.LookupEnv\("BAR"\) directly`
	os.Getenv(`RAW`)        // want `do not use os\.Getenv\("RAW"\) directly`
	os.Getenv(key)          // want `do not use os\.Getenv directly`
	stdos.Getenv("ALIASED") // want `do not use os\.Getenv\("ALIASED"\) directly`
}

func Good() {
	os := fakeOS{}
	_ = os.Getenv("IGNORED")
}
