package warm_tree

func NewWithObserver(
	root string,
	observe func(string),
) *Tree {
	result := New(root)
	result.observe = observe

	return result
}
