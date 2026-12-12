package classify

import (
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/types/answer"
)

func Answer(e error) *answer.Answer {
	if a, okay := constant.Answers[Class(e)]; okay {
		return a
	}

	return constant.UnclassifiedAnswer
}
