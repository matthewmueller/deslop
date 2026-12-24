package example

import (
	"bytes"
	"fmt"
	f "fmt"
)

type fakeFmt struct{}

func (fakeFmt) Println(string) {}

func Hello() {
	fmt.Print("a")   // want `avoid fmt\.Print`
	fmt.Printf("b")  // want `avoid fmt\.Printf`
	fmt.Println("c") // want `avoid fmt\.Println`
	f.Println("d")   // want `avoid fmt\.Println`
}

func Good() {
	var buf bytes.Buffer
	fmt.Fprintln(&buf, "ok")
	_ = fmt.Sprintf("ok")

	fmt := fakeFmt{}
	fmt.Println("ok")
}
