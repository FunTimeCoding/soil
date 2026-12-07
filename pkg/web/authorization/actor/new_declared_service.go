package actor

func NewDeclaredService(name string) *Actor {
	if name == "" {
		return NewNone()
	}

	return NewService(name)
}
