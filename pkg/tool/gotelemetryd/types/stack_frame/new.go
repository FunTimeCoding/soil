package stack_frame

func New(
	module string,
	function string,
	path string,
	line int,
) *Frame {
	return &Frame{Module: module, Function: function, Path: path, Line: line}
}
