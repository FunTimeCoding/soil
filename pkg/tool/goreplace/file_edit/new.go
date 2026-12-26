package file_edit

func New(
	path string,
	input string,
) *Edit {
	return &Edit{Path: path, Input: input}
}
