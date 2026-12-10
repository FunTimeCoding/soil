package user

func New(
	kind string,
	name string,
) *User {
	return &User{Kind: kind, Name: name}
}
