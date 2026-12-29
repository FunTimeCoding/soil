package module_tester

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"

func LibraryParameter(
	packagePath string,
	function string,
) *addition.Parameter {
	return addition.NewParameter(
		packagePath,
		function,
		"",
		"x",
		"context.Context",
		0,
		"x",
	)
}
