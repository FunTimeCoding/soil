package layer

func empty(parent *Layer) *Layer {
	return &Layer{
		parent:      parent,
		written:     map[string][]byte{},
		removed:     map[string]bool{},
		renamed:     map[string]string{},
		original:    map[string][]byte{},
		unread:      map[string]bool{},
		expected:    map[string][]byte{},
		moves:       map[string]string{},
		directories: map[string]bool{},
	}
}
