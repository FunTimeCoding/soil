package connection

import "github.com/funtimecoding/soil/pkg/relational/lite/connection"

func New(path string) *Connection {
	return &Connection{
		writing: connection.NewForeignChecked(path),
		reading: connection.NewForeignReading(path),
	}
}
