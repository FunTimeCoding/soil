package result

func NewConnection(
	host string,
	port int,
) *Connection {
	return &Connection{Host: host, Port: port}
}
