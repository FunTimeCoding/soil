package directory

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
)

func (c *Client) InGroup(
	x context.Context,
	account string,
) (bool, error) {
	connection, e := c.connect(x)

	if e != nil {
		return false, e
	}

	defer errors.PanicClose(connection)
	result, e := connection.Search(c.searchRequest(c.groupFilter, account))

	if e != nil {
		return false, unexpectedSearch(connection.Failure(e))
	}

	return len(result.Entries) > 0, nil
}
