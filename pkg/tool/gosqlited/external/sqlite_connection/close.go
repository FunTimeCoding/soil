package sqlite_connection

import "github.com/funtimecoding/soil/pkg/errors"

func (c *Connection) Close() {
	errors.LogClose(c.reading)
	errors.LogClose(c.writing)
}
