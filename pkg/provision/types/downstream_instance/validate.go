package downstream_instance

import (
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/provision/constant"
)

func (i *Instance) Validate() error {
	if i.Name == "" {
		return validation.New(constant.DownstreamNameless)
	}

	if i.Host == "" {
		return validation.New(constant.DownstreamHostless, i.Name)
	}

	return nil
}
