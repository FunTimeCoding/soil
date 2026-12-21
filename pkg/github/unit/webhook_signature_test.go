package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/github/webhook_signature"
	"strings"
	"testing"
)

func TestWebhookSignatureVerify(t *testing.T) {
	valid := "sha256=aa9e2e3575f5d7098b6caccd790888c36d5fdb63342a73bada2d6a51747a8494"
	assert.NoError(t, webhook_signature.Verify(`{"a":1}`, valid, "secret"))
	e := webhook_signature.Verify(`{"a":1}`, "sha256=forged", "secret")
	assert.String(t, "signature mismatch", e.Error())
	assert.False(t, strings.Contains(e.Error(), valid))
	assert.String(
		t,
		"signature empty",
		webhook_signature.Verify(`{"a":1}`, "", "secret").Error(),
	)
}
