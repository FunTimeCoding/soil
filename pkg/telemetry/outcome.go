package telemetry

import (
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/telemetry/constant"
)

func Outcome(recovered any) string {
	if errors.Interrupted(recovered) {
		return constant.Interrupted
	}

	if recovered != nil {
		return constant.Error
	}

	return constant.Success
}
