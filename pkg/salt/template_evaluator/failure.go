package template_evaluator

import "github.com/funtimecoding/soil/pkg/salt/constant"

func (e *Evaluator) failure(reach constant.Truth) {
	switch {
	case reach == constant.TruthFalse:
		return
	case reach == constant.TruthTrue:
		e.result.Failure = constant.TruthTrue
	case e.result.Failure == constant.TruthFalse:
		e.result.Failure = constant.TruthUnknown
	}
}
