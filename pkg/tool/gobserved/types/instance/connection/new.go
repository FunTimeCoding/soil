package connection

func New(host string) *Connection {
	result := &Connection{}
	result.Host = host

	return result
}
