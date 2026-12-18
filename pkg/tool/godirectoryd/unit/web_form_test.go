package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"io"
	"net/http"
	"net/url"
	"testing"
)

func TestFailedFormKeepsItsAlertAndValuesAtForm(t *testing.T) {
	s := base.New(t).Served()
	var location string

	for range 2 {
		r, f := s.Requester(t).Exchange(
			t.Context(),
			s.Target(constant.CreateGroupPath).
				WithMethod(http.MethodPost).
				WithBody(
					webConstant.FormEncoded,
					[]byte(url.Values{constant.NameField: {"alfa"}}.Encode()),
				).
				HaltRedirects(),
		)
		assert.FatalOnError(t, f)
		errors.PanicClose(r.Body)
		assert.Integer(t, http.StatusSeeOther, r.StatusCode)
		location = r.Header.Get("Location")
	}

	g, h := s.Requester(t).Exchange(
		t.Context(),
		s.Target(location).HaltRedirects(),
	)
	assert.FatalOnError(t, h)
	defer errors.PanicClose(g.Body)
	b, i := io.ReadAll(g.Body)
	assert.FatalOnError(t, i)
	body := string(b)
	assert.StringContains(
		t,
		`<form class="entry" id="create-group" method="post" action="/group/create"><h5>Create group</h5><p role="alert" class="form-alert">`,
		body,
	)
	assert.StringContains(t, `name="name" value="alfa"`, body)
	assert.StringContains(
		t,
		`<form class="entry" id="membership" method="post" action="/group/member/add"><h5>Membership</h5><label>`,
		body,
	)
}
