package module_tester

import "github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"

func ReadFunction() client.AdditionFunction {
	return client.AdditionFunction{
		PackagePath:  "example/pkg/target",
		Name:         "Read",
		Parameter:    "x",
		Type:         "context.Context",
		Argument:     "x",
		Alternatives: new([]string{"t.Context()"}),
	}
}
