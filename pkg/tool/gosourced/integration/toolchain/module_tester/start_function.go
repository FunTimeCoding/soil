package module_tester

import "github.com/funtimecoding/soil/pkg/tool/gosourced/generated/client"

func StartFunction(alternatives ...string) client.AdditionFunction {
	receiver := "Worker"

	return client.AdditionFunction{
		PackagePath:  "example/pkg/worker",
		Name:         "Start",
		Receiver:     &receiver,
		Parameter:    "x",
		Type:         "context.Context",
		Position:     0,
		Argument:     "x",
		Alternatives: &alternatives,
	}
}
