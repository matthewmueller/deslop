package example

type Good struct {
	Username string
	Password string
}

type Bad struct {
	Username, Password string // want `declare one struct field per line; split "Username, Password"`
}
