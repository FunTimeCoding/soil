package layer

func Over(parent *Layer) *Layer {
	result := empty(parent)
	result.trees = parent.trees
	result.roots = parent.roots
	result.generation = parent.generation

	return result
}
