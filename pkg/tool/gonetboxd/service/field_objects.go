package service

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
)

func fieldObjects(names []string) ([]string, error) {
	if len(names) == 0 {
		names = []string{constant.DeviceObjectType, constant.MachineObjectType}
	}

	var result []string

	for _, n := range names {
		t, known := constant.FieldObjects[n]

		if !known {
			return nil, validation.New(constant.FieldObjectUnknown, n)
		}

		result = append(result, t)
	}

	return result, nil
}
