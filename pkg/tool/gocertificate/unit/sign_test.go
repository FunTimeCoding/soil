package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/unit/base"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"testing"
)

func TestSignedRequestBecomesAuthority(t *testing.T) {
	o := base.New(t)
	key := o.MakeRoot()
	o.OpenRequest()
	o.Asked.Reset()
	_, failure, code := o.Run(key, "sign")
	assert.String(t, "", failure)
	assert.Integer(t, 0, code)
	assert.StringContains(
		t,
		`Limited   ["service.example.org"]`,
		o.Asked.String(),
	)
	assert.StringContains(t, "CN=Example Issuing CA", o.Asked.String())
	v, e := o.Client.Authority(t.Context(), "cluster")
	assert.NoError(t, e)
	assert.String(t, "vault", string(v.KeyPlace))
	root, f := o.Client.Authority(
		t.Context(),
		gocertificatedConstant.RootAuthority,
	)
	assert.NoError(t, f)
	assert.NoError(
		t,
		text_armor.DecodeCertificate([]byte(v.Certificate)).CheckSignatureFrom(
			text_armor.DecodeCertificate([]byte(root.Certificate)),
		),
	)
	requests, g := o.Client.ListAuthorityRequests(t.Context())
	assert.NoError(t, g)
	assert.Count(t, 0, requests)
}

func TestDeclinedRequestStaysOpen(t *testing.T) {
	o := base.New(t)
	key := o.MakeRoot()
	o.OpenRequest()
	o.Answer = "n\n"
	_, failure, code := o.Run(key, "sign", "cluster")
	assert.Integer(t, 1, code)
	assert.StringContains(t, "nothing is signed", failure)
	requests, e := o.Client.ListAuthorityRequests(t.Context())
	assert.NoError(t, e)
	assert.Count(t, 1, requests)
}

func TestSignNamesWhatIsOpen(t *testing.T) {
	o := base.New(t)
	key := o.MakeRoot()
	_, failure, code := o.Run(key, "sign")
	assert.Integer(t, 1, code)
	assert.StringContains(t, "no request is open", failure)
	o.OpenRequest()
	_, other, _ := o.Run(key, "sign", "bravo")
	assert.StringContains(t, "no open request is named bravo", other)
}

func TestDiscardedRequestLeavesList(t *testing.T) {
	o := base.New(t)
	o.MakeRoot()
	o.OpenRequest()
	listed, _, _ := o.Run("", constant.ListUsage)
	assert.StringContains(t, `"key_place":"offline"`, listed)
	assert.StringContains(t, `"common_name":"Example Issuing CA"`, listed)
	_, failure, code := o.Run("", "discard", "cluster")
	assert.String(t, "", failure)
	assert.Integer(t, 0, code)
	rest, _, _ := o.Run("", constant.ListUsage)
	assert.StringContains(t, `"requests":[]`, rest)
}
