package downstream_instance

import "github.com/funtimecoding/soil/pkg/web/locator"

func (i *Instance) Locator() *locator.Locator {
	result := locator.New(i.Host)

	if i.Port != 0 {
		result.Port(i.Port)
	}

	if i.Insecure {
		result.Insecure()
	}

	return result
}
