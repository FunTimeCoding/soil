package actor

func NewDeclared(name string) *Actor {
	if name == "" {
		return NewNone()
	}

	return NewSession(name)
}
