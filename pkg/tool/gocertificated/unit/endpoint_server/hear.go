package endpoint_server

import "bufio"

func hear(r *bufio.Reader) bool {
	_, e := r.ReadString('\n')

	return e == nil
}
