package nesting

func good() {
	if true {
		if true {
			if true {
				// depth 3 — OK
			}
		}
	}
}

func goodSwitch(x int) {
	for range 1 {
		switch x {
		case 1:
			if true {
				// for (1) -> switch (2) -> if (3) — OK
			}
		}
	}
}

func bad() { // want "function bad has nesting depth 4"
	if true {
		if true {
			if true {
				if true {
					// depth 4
				}
			}
		}
	}
}
