package module_tester

import "github.com/funtimecoding/soil/pkg/tool/gosourced/types/addition"

func StartContext(alternatives ...string) *addition.Parameter {
	return addition.NewParameter(
		"example/pkg/worker",
		"Start",
		"Worker",
		"x",
		"context.Context",
		0,
		"x",
	).WithAlternatives(alternatives...)
}
