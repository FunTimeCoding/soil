package error_response

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	"github.com/funtimecoding/soil/pkg/errors/remediable"
)

func New(e error) *Error {
	result := &Error{Error: e.Error()}

	if c := classify.Carried(e); c != "" {
		result.Class = &c
	}

	if r := remediable.Remedy(e); r != "" {
		result.Remedy = &r
	}

	return result
}
