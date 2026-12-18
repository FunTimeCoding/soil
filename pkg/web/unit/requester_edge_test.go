package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/errors/unreachable"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/locator"
	"github.com/funtimecoding/soil/pkg/web/requester"
	"github.com/funtimecoding/soil/pkg/web/requester/authorizer/basic"
	"github.com/funtimecoding/soil/pkg/web/requester/request"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/funtimecoding/soil/pkg/web/unit/failing_dialer"
	"github.com/funtimecoding/soil/pkg/web/unit/requester_tester"
	"github.com/funtimecoding/soil/pkg/web/upstream_server"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"syscall"
	"testing"
)

func TestCredentialsStayOnTheirHost(t *testing.T) {
	own := upstream_server.New(t, upstream_server.WithAnswer("alfa"))
	other := upstream_server.New(t, upstream_server.WithAnswer("bravo"))
	r := requester_tester.New(t, own.URL)
	r.WithAuthorizer(basic.New("charlie", "delta"))
	_, e := r.Bytes(t.Context(), request.Get("/items"))
	assert.FatalOnError(t, e)
	_, e = r.Bytes(
		t.Context(),
		request.Absolute(join.Empty(other.URL, "/files/a.png")),
	)
	assert.FatalOnError(t, e)
	assert.True(t, own.Last().Header.Get(constant.AuthorizationHeader) != "")
	assert.String(t, "", other.Last().Header.Get(constant.AuthorizationHeader))
}

func TestUnknownHostIsNotRetried(t *testing.T) {
	d := failing_dialer.New(
		&net.DNSError{Err: "no such host", Name: "echo.example"},
	)
	owned := requester.New(locator.New("echo.example")).
		WithClient(d.Client()).
		WithBackoff(0)
	defer owned.Close()
	_, e := owned.
		Bytes(t.Context(), request.Get("/items"))
	assert.True(t, unreachable.Is(e))
	assert.Integer(t, 1, d.Attempts())
}

func TestRefusedConnectionIsRetried(t *testing.T) {
	d := failing_dialer.New(os.NewSyscallError("connect", syscall.ECONNREFUSED))
	owned := requester.New(locator.New("echo.example")).
		WithClient(d.Client()).
		WithBackoff(0)
	defer owned.Close()
	_, e := owned.
		Bytes(t.Context(), request.Get("/items"))
	assert.True(t, unreachable.Is(e))
	assert.Integer(t, 3, d.Attempts())
}

func TestPatchSendsNotation(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("{}"))
	_, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.New(http.MethodPatch, "/items/1").WithNotation(
			map[string]string{"name": "alfa"},
		),
	)
	assert.FatalOnError(t, e)
	r := s.Last()
	assert.String(t, http.MethodPatch, r.Method)
	assert.String(
		t,
		"application/json",
		r.Header.Get(constant.ContentTypeHeader),
	)
	b, f := io.ReadAll(r.Body)
	assert.FatalOnError(t, f)
	assert.String(t, `{"name":"alfa"}`, string(b))
}

func TestUntrustedCertificateIsUnreachable(t *testing.T) {
	s := httptest.NewTLSServer(http.NotFoundHandler())
	t.Cleanup(s.Close)
	trusting := requester.New(locator.New("unused.example"))
	defer trusting.Close()
	_, e := trusting.Bytes(t.Context(), request.Absolute(s.URL))
	assert.True(t, unreachable.Is(e))
	assert.StringContains(t, "untrusted certificate", e.Error())
	p := stall_client.New().Untrusted().Build()
	defer p.Close()
	insecure := requester.New(locator.New("unused.example"))
	defer insecure.Close()
	insecure.WithClient(p.Client())
	_, e = insecure.Bytes(t.Context(), request.Absolute(s.URL))
	assert.True(t, !unreachable.Is(e))
}

func TestRefusalReadsCommonShapes(t *testing.T) {
	for body, expect := range map[string]string{
		`{"detail":"alfa"}`:                  "alfa",
		`{"errorMessages":["bravo"]}`:        "bravo",
		`{"error":{"message":"charlie"}}`:    "charlie",
		`{"errors":[{"title":"delta"}]}`:     "delta",
		`{"errors":[{"detail":"echo"}]}`:     "echo",
		`{"errorMessage":"foxtrot"}`:         "foxtrot",
		`{"title":"golf"}`:                   "golf",
		`{"title":"hotel","detail":"india"}`: "india",
	} {
		s := upstream_server.New(
			t,
			upstream_server.WithStatus(http.StatusBadRequest),
			upstream_server.WithAnswer(body),
		)
		_, e := requester_tester.New(t, s.URL).Bytes(
			t.Context(),
			request.Get("/items"),
		)
		assert.StringContains(t, join.Empty("status: 400: ", expect), e.Error())
	}
}

func TestAnswerThatIsNotNotationIsUnexpected(t *testing.T) {
	s := upstream_server.New(t, upstream_server.WithAnswer("<html>"))
	var out requester_tester.Named
	e := requester_tester.New(t, s.URL).Notation(
		t.Context(),
		request.Get("/items"),
		&out,
	)
	assert.True(t, unexpected.Is(e))
	assert.StringContains(t, "/items: answer is not JSON", e.Error())
}

func TestNoContentSucceeds(t *testing.T) {
	s := upstream_server.New(
		t,
		upstream_server.WithStatus(http.StatusNoContent),
	)
	b, e := requester_tester.New(t, s.URL).Bytes(
		t.Context(),
		request.New(http.MethodDelete, "/items/1"),
	)
	assert.FatalOnError(t, e)
	assert.Count(t, 0, b)
}
