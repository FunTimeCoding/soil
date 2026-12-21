package model_session

import "github.com/funtimecoding/soil/pkg/errors"

func Destroy(s *Session) {
	if s.Session != nil {
		errors.Panic(s.Session.Destroy())
	}

	if s.OutputTensor != nil {
		errors.Panic(s.OutputTensor.Destroy())
	}

	if s.AttentionMaskTensor != nil {
		errors.Panic(s.AttentionMaskTensor.Destroy())
	}

	if s.InputIDsTensor != nil {
		errors.Panic(s.InputIDsTensor.Destroy())
	}
}
