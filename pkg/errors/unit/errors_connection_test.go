package unit

import (
	"errors"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/connection"
	"github.com/funtimecoding/soil/pkg/errors/constant"
	"github.com/funtimecoding/soil/pkg/errors/dropped"
	"github.com/funtimecoding/soil/pkg/errors/timeout"
	"github.com/funtimecoding/soil/pkg/errors/unit/stalled"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"io"
	"net"
	"net/url"
	"os"
	"syscall"
	"testing"
)

func TestConnectionRefusedIsUnreachable(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Get",
			URL: "http://alfa.example:8080/api/items?api_key=secret",
			Err: &net.OpError{
				Op:  "dial",
				Net: "tcp",
				Err: os.NewSyscallError("connect", syscall.ECONNREFUSED),
			},
		},
	)
	assert.True(t, unreachable.Is(f))
	assert.String(t, "alfa.example:8080: connection refused", f.Error())
	assert.String(t, "/api/items", f.Path)
	assert.Strings(
		t,
		[]string{"unreachable", "alfa.example:8080"},
		f.Fingerprint(),
	)
}

func TestConnectionUnknownHostIsUnreachable(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Get",
			URL: "https://bravo.example/",
			Err: &net.DNSError{Err: "no such host", Name: "bravo.example"},
		},
	)
	assert.True(t, unreachable.Is(f))
	assert.String(t, "bravo.example: unknown host", f.Error())
}

func TestConnectionNoRouteIsUnreachable(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Get",
			URL: "http://charlie.example:8080/api/status",
			Err: &net.OpError{
				Op:  "dial",
				Net: "tcp",
				Err: os.NewSyscallError("connect", syscall.EHOSTUNREACH),
			},
		},
	)
	assert.True(t, unreachable.Is(f))
	assert.String(t, "charlie.example:8080: no route to host", f.Error())
}

func TestConnectionNetworkDownIsUnreachable(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Post",
			URL: "https://delta.example/token",
			Err: &net.OpError{
				Op:  "dial",
				Net: "tcp",
				Err: os.NewSyscallError("connect", syscall.ENETDOWN),
			},
		},
	)
	assert.True(t, unreachable.Is(f))
	assert.String(t, "delta.example: network is down", f.Error())
}

func TestConnectionDeadlineIsTimeout(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Get",
			URL: "http://charlie.example:8594/api/processes",
			Err: &net.OpError{Op: "dial", Net: "tcp", Err: stalled.New()},
		},
	)
	assert.True(t, timeout.Is(f))
	assert.String(t, "charlie.example:8594: timed out", f.Error())
}

func TestConnectionBrokenAnswerIsDropped(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Get",
			URL: "https://delta.example/repos",
			Err: io.ErrUnexpectedEOF,
		},
	)
	assert.True(t, dropped.Is(f))
	assert.String(t, "delta.example: connection dropped", f.Error())
}

func TestLostHttp2ConnectionIsDropped(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Get",
			URL: "https://echo.example:8583/api/sessions?limit=50",
			Err: errors.New(constant.ConnectionLost),
		},
	)
	assert.True(t, dropped.Is(f))
	assert.String(t, "echo.example:8583: connection dropped", f.Error())
	assert.String(t, "/api/sessions", f.Path)
	assert.Strings(t, []string{"dropped", "echo.example:8583"}, f.Fingerprint())
}

func TestIdleConnectionClosedByServerIsDropped(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Put",
			URL: "http://foxtrot.example:8080/api/items/alfa",
			Err: errors.New(constant.IdleClosed),
		},
	)
	assert.True(t, dropped.Is(f))
	assert.String(t, "foxtrot.example:8080: connection dropped", f.Error())
}

func TestServerGoingAwayIsDropped(t *testing.T) {
	f := connection.Classify(
		&url.Error{
			Op:  "Post",
			URL: "https://golf.example:8443/api/items",
			Err: errors.New(
				`http2: server sent GOAWAY and closed the connection; LastStreamID=1, ErrCode=NO_ERROR, debug=""`,
			),
		},
	)
	assert.True(t, dropped.Is(f))
	assert.String(t, "golf.example:8443: connection dropped", f.Error())
}

func TestConnectionLeavesOtherErrorsAlone(t *testing.T) {
	assert.Nil(t, connection.Classify(errors.New("bad request")))
	assert.Nil(t, connection.Classify(nil))
}
