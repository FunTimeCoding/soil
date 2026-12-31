package unit

import (
	"crypto/ecdh"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gocertificate/unit/base"
	gocertificatedConstant "github.com/funtimecoding/soil/pkg/tool/gocertificated/constant"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/domain/text_armor"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/unit/authority_tester"
	"strings"
	"testing"
)

func TestUnusableKeyStaysSecret(t *testing.T) {
	o := base.New(t)
	key := o.MakeRoot()
	o.OpenRequest()
	body := strings.Split(key, "\n")[1]
	unarmored := "not a PEM-armored private key"
	o.AssertSecret(body, body, unarmored)
	o.AssertSecret(key[:len(key)/2], body, unarmored)
	labelled := strings.ReplaceAll(key, gocertificatedConstant.KeyBlock, body)
	o.AssertSecret(labelled, body, unarmored)
	o.AssertSecret(join.Empty(key, body), body, "followed by something else")
	o.AssertSecret(
		strings.Replace(key, body[:8], "AAAAAAAA", 1),
		body[8:],
		"cannot be read",
	)
	o.AssertSecret(strings.Repeat(body, 2000), body, "longer than a key")
	other := string(
		text_armor.MarshalKey(authority_tester.NewRoot().Material().Key),
	)
	o.AssertSecret(
		other,
		strings.Split(other, "\n")[1],
		"not the one of this authority",
	)
	assert.Count(t, 0, o.Daemon.Reporter.Events())
}

func TestKeyThatCannotSignStaysSecret(t *testing.T) {
	k, e := ecdh.X25519().GenerateKey(rand.Reader)
	assert.NoError(t, e)
	b, f := x509.MarshalPKCS8PrivateKey(k)
	assert.NoError(t, f)
	key := pem.EncodeToMemory(
		&pem.Block{Type: gocertificatedConstant.KeyBlock, Bytes: b},
	)
	base.New(t).AssertSecret(
		string(key),
		strings.Split(string(key), "\n")[1],
		"cannot sign",
	)
	defer func() {
		assert.String(t, "key cannot sign", fmt.Sprint(recover()))
	}()
	text_armor.DecodeKey(key)
}
