package view

import (
	"github.com/funtimecoding/soil/pkg/errors/classify"
	errorsConstant "github.com/funtimecoding/soil/pkg/errors/constant"
)

func caughtStatus(caught any) int {
	if e, okay := caught.(error); okay {
		return classify.Answer(e).Status
	}

	return errorsConstant.UnclassifiedAnswer.Status
}
