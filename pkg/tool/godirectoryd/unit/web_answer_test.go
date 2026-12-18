package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/funtimecoding/soil/pkg/errors/unexpected"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/constant"
	"github.com/funtimecoding/soil/pkg/tool/godirectoryd/unit/base"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"net/http"
	"net/url"
	"testing"
)

func TestFormFaultShowsErrorPageAndIsCaptured(t *testing.T) {
	b := base.New(t)
	b.Source.Failure = unexpected.Format("directory answered nonsense")
	s := b.Served()
	r, e := s.Requester(t).Exchange(
		t.Context(),
		s.Target(constant.CreateGroupPath).
			WithMethod(http.MethodPost).
			WithBody(
				webConstant.FormEncoded,
				[]byte(url.Values{constant.NameField: {"alfa"}}.Encode()),
			).
			HaltRedirects(),
	)
	assert.FatalOnError(t, e)
	errors.PanicClose(r.Body)
	assert.Integer(t, http.StatusInternalServerError, r.StatusCode)
	assert.Count(t, 1, b.Reporter.Events())
}

func TestFormRefusalGoesBackToFormQuietly(t *testing.T) {
	b := base.New(t)
	s := b.Served()

	for range 2 {
		r, e := s.Requester(t).Exchange(
			t.Context(),
			s.Target(constant.CreateGroupPath).
				WithMethod(http.MethodPost).
				WithBody(
					webConstant.FormEncoded,
					[]byte(url.Values{constant.NameField: {"alfa"}}.Encode()),
				).
				HaltRedirects(),
		)
		assert.FatalOnError(t, e)
		errors.PanicClose(r.Body)
		assert.Integer(t, http.StatusSeeOther, r.StatusCode)
	}

	assert.Count(t, 0, b.Reporter.Events())
}
