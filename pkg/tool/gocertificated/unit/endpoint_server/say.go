package endpoint_server

import (
	"io"
	"net"
)

func say(
	c net.Conn,
	text string,
) bool {
	_, e := io.WriteString(c, text)

	return e == nil
}
