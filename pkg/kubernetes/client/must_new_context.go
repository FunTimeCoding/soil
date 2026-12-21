package client

import "github.com/funtimecoding/soil/pkg/errors"

func MustNewContext(
	configurationPath string,
	cluster string,
) *Client {
	result, e := NewContext(configurationPath, cluster)
	errors.Panic(e)

	return result
}
