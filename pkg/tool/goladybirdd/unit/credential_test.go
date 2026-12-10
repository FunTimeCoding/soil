package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_found"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/unit/service_tester"
	"testing"
)

func TestCredentialOffersHandedIn(t *testing.T) {
	calls := service_tester.New(t).Offers().Client.Calls()
	assert.Count(t, 1, calls)
	assert.String(
		t,
		"(token, kind, first, second) => window.credentialOffers(token, kind, first, second)",
		calls[0].Declaration,
	)
	assert.String(
		t,
		`[{"type":"string","value":"fixture-secret"},{"type":"string","value":"offers"},{"type":"array","value":[{"type":"array","value":[{"type":"string","value":"Gate"},{"type":"string","value":"bravo@gate.example"}]}]},{"type":"string","value":""}]`,
		notation.Encode(calls[0].Arguments, false),
	)
}

func TestCredentialFillHandsPassword(t *testing.T) {
	o := service_tester.New(t).Offers()
	o.Client.SetResult(
		constant.CredentialReceive,
		`{"type":"string","value":"filled"}`,
	)
	assert.FatalOnError(
		t,
		o.Service().Credential(
			t.Context(),
			o.Message("alfa", `{"kind":"fill","offer":0,"trusted":true}`),
		),
	)
	calls := o.Client.Calls()
	assert.Count(t, 2, calls)
	assert.String(
		t,
		`[{"type":"string","value":"fixture-secret"},{"type":"string","value":"fill"},{"type":"string","value":"bravo@gate.example"},{"type":"string","value":"hunter2"}]`,
		notation.Encode(calls[1].Arguments, false),
	)
}

func TestCredentialUntrustedFillValidation(t *testing.T) {
	o := service_tester.New(t).Offers()
	e := o.Service().Credential(
		t.Context(),
		o.Message("alfa", `{"kind":"fill","offer":0,"trusted":false}`),
	)
	assert.True(t, validation.Is(e))
	assert.Count(t, 1, o.Client.Calls())
}

func TestCredentialFillAfterHostChangeValidation(t *testing.T) {
	o := service_tester.New(t).Offers()
	assert.FatalOnError(
		t,
		o.Client.Navigate(t.Context(), "alfa", "https://other.example/"),
	)
	e := o.Service().Credential(
		t.Context(),
		o.Message("alfa", `{"kind":"fill","offer":0,"trusted":true}`),
	)
	assert.True(t, validation.Is(e))
	assert.Count(t, 1, o.Client.Calls())
}

func TestCredentialUnknownOfferNotFound(t *testing.T) {
	o := service_tester.New(t).Offers()
	e := o.Service().Credential(
		t.Context(),
		o.Message("alfa", `{"kind":"fill","offer":5,"trusted":true}`),
	)
	assert.True(t, not_found.Is(e))
	assert.Count(t, 1, o.Client.Calls())
}

func TestCredentialFillWithoutOffersNotFound(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddContext("alfa", "https://gate.example/")
	e := o.Service().Credential(
		t.Context(),
		o.Message("alfa", `{"kind":"fill","offer":0,"trusted":true}`),
	)
	assert.True(t, not_found.Is(e))
	assert.Count(t, 0, o.Client.Calls())
}

func TestCredentialOtherChannelIgnored(t *testing.T) {
	o := service_tester.New(t)
	o.Client.AddContext("alfa", "https://gate.example/")
	r := o.Message("alfa", `{"kind":"offers"}`)
	r.Parameters = []byte(
		`{"channel":"other","data":{"type":"string","value":"{}"},"source":{"context":"alfa"}}`,
	)
	assert.FatalOnError(t, o.Service().Credential(t.Context(), r))
	assert.Count(t, 0, o.Client.Calls())
}
