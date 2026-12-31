package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/unit/base"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"testing"
)

func TestRootRegisteredWithoutKey(t *testing.T) {
	o := base.New(t)
	key := o.MakeRoot()
	assert.True(t, o.Key.Closed)
	assert.False(t, o.Early)
	k, e := text_armor.ParseKey([]byte(key))
	assert.NoError(t, e)
	root, f := o.Client.Authority(
		t.Context(),
		gocertificatedConstant.RootAuthority,
	)
	assert.NoError(t, f)
	assert.String(t, "offline", string(root.KeyPlace))
	assert.Strings(t, []string{"example.org"}, *root.PermittedDomain)
	c := text_armor.DecodeCertificate([]byte(root.Certificate))
	assert.Any(t, c.PublicKey, k.Public())
	assert.Count(t, 2, c.ExcludedIPRanges)
}

func TestUnstoredRootUnregistered(t *testing.T) {
	for _, answer := range []string{"n\n", "\n", "", "maybe\n"} {
		o := base.New(t)
		o.Answer = answer
		_, failure, code := o.Run("", base.RootArgument()...)
		assert.Integer(t, 1, code)
		assert.StringContains(t, "nothing is registered", failure)
		_, e := o.Client.Authority(
			t.Context(),
			gocertificatedConstant.RootAuthority,
		)
		assert.True(t, not_found.Is(e))
	}
}

func TestSecondRootMakesNoKey(t *testing.T) {
	o := base.New(t)
	o.MakeRoot()
	o.Key.Reset()
	_, failure, code := o.Run("", base.RootArgument()...)
	assert.Integer(t, 1, code)
	assert.StringContains(t, "already has a root", failure)
	assert.String(t, "", o.Key.String())
}

func TestRootWithoutDomainMakesNoKey(t *testing.T) {
	o := base.New(t)
	arguments := base.RootArgument()
	arguments[len(arguments)-1] = ""
	_, failure, code := o.Run("", arguments...)
	assert.Integer(t, 1, code)
	assert.StringContains(t, "names its permitted domains", failure)
	assert.String(t, "", o.Key.String())
}
