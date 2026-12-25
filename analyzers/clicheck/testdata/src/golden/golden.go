package golden

import "flag"

var update = flag.Bool("update", false, "update golden files")

func Update() bool {
	return *update
}
