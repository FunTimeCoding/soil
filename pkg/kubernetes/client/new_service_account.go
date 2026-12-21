package client

import "github.com/funtimecoding/soil/pkg/errors"

func NewServiceAccount(cluster string) *Client {
	result, e := TryServiceAccount(cluster)
	errors.Panic(e)

	return result
}
