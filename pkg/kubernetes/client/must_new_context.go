package client

import "github.com/funtimecoding/soil/pkg/errors"

func MustNewContext(
	configurationPath string,
	cluster string,
) *Client {
	result, e := NewContext(configurationPath, cluster)
	errors.PanicOnError(e)

	return result
}
