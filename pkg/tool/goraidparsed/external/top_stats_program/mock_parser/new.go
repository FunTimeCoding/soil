package mock_parser

import "github.com/funtimecoding/soil/pkg/failure"

func New() *Parser {
	result := &Parser{}
	result.failures = failure.New(result.WriteReport)

	return result
}
