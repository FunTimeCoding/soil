package model_context_configuration

import (
	"github.com/funtimecoding/soil/pkg/generative/constant"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/system"
)

func Read(directory string) (*Configuration, error) {
	b, e := system.ReadBytes(directory, constant.ModelContextConfigurationFile)

	if e != nil {
		return nil, e
	}

	var result Configuration

	if f := notation.DecodeBytes(b, &result); f != nil {
		return nil, f
	}

	return &result, nil
}
