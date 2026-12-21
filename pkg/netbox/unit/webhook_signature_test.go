package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/netbox/webhook_signature"
	"strings"
	"testing"
)

func TestWebhookSignatureVerify(t *testing.T) {
	valid := "42f08c0da01c9a46d4e5663d5f2140526a016507c598182c6769cca2bcf7ba43c395b719b01d288f5ad322564dce1d40ca28ef50b876fc49a33d13d6783114dd"
	assert.NoError(t, webhook_signature.Verify(`{"a":1}`, valid, "secret"))
	e := webhook_signature.Verify(`{"a":1}`, "forged", "secret")
	assert.String(t, "signature mismatch", e.Error())
	assert.False(t, strings.Contains(e.Error(), valid))
}
