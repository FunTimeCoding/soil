package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/base"
	"net/url"
	"strings"
	"testing"
)

func TestWhitelistPageKeepsDomain(t *testing.T) {
	s := base.New(t)
	v := s.Served()
	body := v.PostBody(
		t,
		constant.KeepPath,
		url.Values{constant.DomainField: {" .Gate.Example"}},
	)
	assert.StringContains(t, "<td>gate.example</td>", body)
	assert.StringContains(
		t,
		"<td>gate.example</td>",
		v.Body(t, constant.WhitelistPath),
	)
}

func TestWhitelistPageRefusedDomainAlert(t *testing.T) {
	s := base.New(t)
	body := s.Served().PostBody(
		t,
		constant.KeepPath,
		url.Values{constant.DomainField: {"https://gate.example"}},
	)
	assert.StringContains(t, "not a bare domain", body)
	assert.StringContains(t, `value="https://gate.example"`, body)
	assert.False(t, strings.Contains(body, "<td>gate.example</td>"))
	assert.Count(t, 0, s.Reporter.Events())
}

func TestWhitelistPageReleaseRemovesDomain(t *testing.T) {
	s := base.New(t)
	v := s.Served()
	v.PostBody(
		t,
		constant.KeepPath,
		url.Values{constant.DomainField: {"gate.example"}},
	)
	body := v.PostBody(
		t,
		constant.ReleasePath,
		url.Values{constant.DomainField: {"gate.example"}},
	)
	assert.False(t, strings.Contains(body, "<td>gate.example</td>"))
	assert.StringContains(t, "No domain kept yet", body)
}
