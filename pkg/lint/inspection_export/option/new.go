package option

func New(
	root string,
	export string,
) *Inspection {
	return &Inspection{Root: root, Export: export}
}
