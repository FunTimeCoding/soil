package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/request_context"
	"github.com/funtimecoding/soil/pkg/web/unit/request_context_tester"
	"net/http"
	"testing"
)

func TestAttributeOmitsBodyAndHeaders(t *testing.T) {
	m := request_context_tester.AttributeMap(
		request_context_tester.New().Attribute(),
	)
	assert.MapValue(t, "/hook", m, constant.TelemetryPath)
	assert.MapNotHasKey(t, m, constant.TelemetryBody)
	assert.MapNotHasKey(t, m, constant.TelemetryBodySize)
	assert.MapNotHasKey(t, m, "http.request.header.authorization")
}

func TestWebhookAttributeCarriesBodyAndHeaders(t *testing.T) {
	m := request_context_tester.AttributeMap(
		request_context_tester.New().WebhookAttribute(),
	)
	assert.MapValue(t, "/hook", m, constant.TelemetryPath)
	assert.MapValue(t, "payload", m, constant.TelemetryBody)
	assert.MapValue(t, int64(7), m, constant.TelemetryBodySize)
	assert.MapValue(
		t,
		[]string{"redacted"},
		m,
		"http.request.header.authorization",
	)
}

func TestWebhookAttributeRedactsDeclaredHeader(t *testing.T) {
	m := request_context_tester.AttributeMap(
		request_context_tester.Delivery(
			"{}",
			http.Header{
				"X-Alfa-Token":    {"secret"},
				"X-Hub-Signature": {"sha256=bravo"},
			},
		).WithCredential(
			request_context.Credential{Headers: []string{"x-alfa-token"}},
		).WebhookAttribute(),
	)
	assert.MapValue(
		t,
		[]string{"redacted"},
		m,
		"http.request.header.x-alfa-token",
	)
	assert.MapValue(
		t,
		[]string{"sha256=bravo"},
		m,
		"http.request.header.x-hub-signature",
	)
	assert.MapValue(t, "{}", m, constant.TelemetryBody)
}

func TestWebhookAttributeRedactsDeclaredFormField(t *testing.T) {
	m := request_context_tester.AttributeMap(
		request_context_tester.Delivery(
			"command=%2Freport&token=secret",
			http.Header{},
		).WithCredential(
			request_context.Credential{Fields: []string{"token"}},
		).WebhookAttribute(),
	)
	assert.MapValue(
		t,
		"command=%2Freport&token=redacted",
		m,
		constant.TelemetryBody,
	)
	assert.MapValue(t, int64(30), m, constant.TelemetryBodySize)
}

func TestWebhookAttributeRedactsUnreadableFormWhole(t *testing.T) {
	c := request_context_tester.Delivery("token=%zz", http.Header{})
	c.WithCredential(request_context.Credential{Fields: []string{"token"}})
	m := request_context_tester.AttributeMap(c.WebhookAttribute())
	assert.MapValue(t, "redacted", m, constant.TelemetryBody)
}
