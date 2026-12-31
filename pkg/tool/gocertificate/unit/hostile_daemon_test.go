package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/unit/base"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/model/authority_request"
	"testing"
)

func TestRequestBeyondRootUnsigned(t *testing.T) {
	for reason, change := range map[string]func(*authority_request.Request){
		"does not permit the domain example.net": func(
			q *authority_request.Request,
		) {
			q.PermittedDomain = []string{"example.net"}
		},
		"names its permitted domains": func(q *authority_request.Request) {
			q.PermittedDomain = nil
		},
		"does not permit the address": func(q *authority_request.Request) {
			q.PermittedAddress = []string{"192.0.2.0/24"}
		},
		"is not PEM-armored": func(q *authority_request.Request) {
			q.Text = ""
		},
	} {
		t.Run(
			reason,
			func(t *testing.T) {
				o := base.New(t)
				key := o.MakeRoot()
				o.OpenRequest()
				o.AlterRequest(change)
				o.Asked.Reset()
				_, failure, code := o.Run(key, "sign")
				assert.Integer(t, 1, code)
				assert.StringContains(t, reason, failure)
				assert.String(t, "", o.Asked.String())
			},
		)
	}
}

func TestHostileNameShownEscaped(t *testing.T) {
	o := base.New(t)
	key := o.MakeRoot()
	o.OpenRequest()
	o.AlterRequest(
		func(q *authority_request.Request) { q.Name = "alfa\x1b[2J" },
	)
	o.Asked.Reset()
	o.Run(key, "sign")
	assert.StringContains(t, `"alfa\x1b[2J"`, o.Asked.String())
	assert.StringNotContains(t, "\x1b", o.Asked.String())
}
