package warm_tree

func WithObserver(observe func(string)) Option {
	return func(t *Tree) {
		t.observe = observe
	}
}
