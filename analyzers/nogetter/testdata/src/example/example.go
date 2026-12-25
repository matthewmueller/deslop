package example

import "ext"

type User struct {
	name  string
	bytes []byte
}

func (u *User) GetName() string { // want "method GetName should be renamed to Name; avoid Get prefixes"
	return u.name
}

func (u *User) getName() string {
	return u.name
}

func (u *User) GetBytes() []byte { // want "method GetBytes should be renamed to Bytes; avoid Get prefixes"
	return u.bytes
}

func (u *User) Get() string {
	return u.name
}

func (u *User) Name() string {
	return u.name
}

// GetID implements SomeInterface.
func (u *User) GetID() string {
	return "123"
}

type externalUserImpl struct{}

var _ ext.User = (*externalUserImpl)(nil)

// Allowed automatically via compile-time interface assertion above.
func (e *externalUserImpl) GetEmail() string {
	return "a@b.com"
}
