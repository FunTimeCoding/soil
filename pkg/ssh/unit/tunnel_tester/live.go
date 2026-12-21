package tunnel_tester

import (
	"bufio"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"io"
	"net"
	"net/http"
	"time"
)

func (o *Tester) Live(port int) net.Conn {
	o.t.Helper()
	result, e := net.DialTimeout(
		"tcp",
		fmt.Sprintf("127.0.0.1:%d", port),
		time.Second,
	)
	assert.NoError(o.t, e)
	o.t.Cleanup(func() { errors.LogReclose(result) })
	_, f := io.WriteString(
		result,
		"GET / HTTP/1.1\r\nHost: alfa.example\r\n\r\n",
	)
	assert.NoError(o.t, f)
	r, g := http.ReadResponse(bufio.NewReader(result), nil)
	assert.NoError(o.t, g)
	defer errors.PanicClose(r.Body)
	body, h := io.ReadAll(r.Body)
	assert.NoError(o.t, h)
	assert.String(o.t, "alfa", string(body))

	return result
}
