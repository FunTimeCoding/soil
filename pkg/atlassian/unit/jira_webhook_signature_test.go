package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/atlassian/jira/webhook_signature"
	"testing"
)

func TestJiraWebhookSignatureVerify(t *testing.T) {
	assert.NoError(
		t,
		webhook_signature.Verify(
			`{"a":1}`,
			"sha256=aa9e2e3575f5d7098b6caccd790888c36d5fdb63342a73bada2d6a51747a8494",
			"secret",
		),
	)
	assert.String(
		t,
		"signature mismatch",
		webhook_signature.Verify(`{"a":1}`, "sha256=forged", "secret").Error(),
	)
	assert.String(
		t,
		"signature empty",
		webhook_signature.Verify(`{"a":1}`, "", "secret").Error(),
	)
	assert.String(
		t,
		"secret empty",
		webhook_signature.Verify(
			`{"a":1}`,
			"sha256=aa9e2e3575f5d7098b6caccd790888c36d5fdb63342a73bada2d6a51747a8494",
			"",
		).Error(),
	)
}
