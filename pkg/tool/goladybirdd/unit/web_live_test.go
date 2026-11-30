package unit

import (
	"bufio"
	"context"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestLiveStreamCarriesBothTablesAndHearsKeep(t *testing.T) {
	s := base.New(t)
	v := s.Served()
	x, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	q, e := http.NewRequestWithContext(
		x,
		http.MethodGet,
		v.Address(webConstant.LivePath),
		nil,
	)
	assert.FatalOnError(t, e)
	r, f := v.Client().Do(q)
	assert.FatalOnError(t, f)
	defer errors.PanicClose(r.Body)
	stream := bufio.NewReader(r.Body)
	s.AwaitLine(stream, "event: whitelist")
	s.AwaitLine(stream, "event: cookies")
	v.PostBody(
		t,
		constant.KeepPath,
		url.Values{constant.DomainField: {"gate.example"}},
	)
	s.AwaitLine(stream, "<td>gate.example</td>")
}

func TestLivePagesNameTheirEvents(t *testing.T) {
	v := base.New(t).Served()
	assert.StringContains(
		t,
		`sse-swap="whitelist"`,
		v.Body(t, constant.WhitelistPath),
	)
	assert.StringContains(
		t,
		`sse-swap="cookies"`,
		v.Body(t, constant.CookiesPath),
	)
}
