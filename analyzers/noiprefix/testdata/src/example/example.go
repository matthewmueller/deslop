package example

type IStore interface { // want `avoid "I" prefix on interface IStore; rename to Store`
	Get(id string) string
}

type Store interface {
	Get(id string) string
}

type IO interface {
	Read()
}

type IWidget struct{}
