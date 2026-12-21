package keepass

import "github.com/funtimecoding/soil/pkg/errors"

func MustNew(
	database string,
	password string,
) *Client {
	result, e := New(database, password)
	errors.Panic(e)

	return result
}
