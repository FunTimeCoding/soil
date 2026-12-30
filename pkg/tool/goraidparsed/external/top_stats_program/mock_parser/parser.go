package mock_parser

import "github.com/funtimecoding/soil/pkg/failure"

type Parser struct {
	failures *failure.Failure
	report   string
	calls    int
	workdir  string
}
