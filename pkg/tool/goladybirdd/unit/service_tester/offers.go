package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gocredentiald/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/constant"
)

func (o *Tester) Offers() *Tester {
	o.t.Helper()
	o.Client.AddContext("alfa", "https://Gate.Example/sign-in")
	o.Credential.HostEntries["gate.example"] = []client.Entry{
		{Identifier: "e1", Title: "Gate", User: "bravo@gate.example"},
	}
	o.Credential.Passwords["e1"] = "hunter2"
	o.Client.SetResult(
		constant.CredentialReceive,
		`{"type":"string","value":"shown"}`,
	)
	assert.FatalOnError(
		o.t,
		o.Service().Credential(
			o.t.Context(),
			o.Message("alfa", `{"kind":"offers"}`),
		),
	)

	return o
}
