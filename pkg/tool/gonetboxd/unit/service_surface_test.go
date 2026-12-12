package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	generativeConstant "github.com/funtimecoding/soil/pkg/generative/constant"
	netboxConstant "github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/notation"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/base"
	"net/http"
	"testing"
)

func TestServiceRoundTripThroughRest(t *testing.T) {
	s := base.New(t)
	d := s.Source.SeedDevice("alfa")
	s.Source.SeedHostAddress(
		"alfa",
		"192.0.2.7/32",
		netboxConstant.InterfaceAddress,
		d.Identifier,
	)
	c := s.GeneratedClient()
	created, e := c.CreateServiceWithResponse(
		t.Context(),
		client.CreateServiceRequest{
			Name:               "delta",
			Device:             new("alfa"),
			Protocol:           "tcp",
			Ports:              []int32{8080},
			Addresses:          &[]string{"192.0.2.7"},
			Description:        new("delta"),
			DomainNameOverride: new("delta.example.org"),
		},
	)
	assert.FatalOnError(t, e)
	assert.Integer(t, http.StatusCreated, created.StatusCode())
	listed, f := c.ListServicesWithResponse(
		t.Context(),
		&client.ListServicesParams{Device: new("alfa")},
	)
	assert.FatalOnError(t, f)
	assert.Count(t, 1, *listed.JSON200)
	assert.Any(
		t,
		client.Service{
			Identifier:         created.JSON201.Identifier,
			Name:               "delta",
			Device:             new("alfa"),
			Protocol:           "tcp",
			Ports:              []int32{8080},
			Addresses:          &[]string{"192.0.2.7"},
			Description:        new("delta"),
			DomainNameOverride: new("delta.example.org"),
		},
		*(*listed.JSON200)[0],
	)
}

func TestServiceToolsCreateAndUpdate(t *testing.T) {
	s := base.New(t)
	s.Source.SeedVirtualMachine("bravo")
	c := s.Tools()
	var created client.Service
	notation.MustDecode(
		c.MustCallTool(
			constant.CreateService,
			map[string]any{
				generativeConstant.ParameterName: "foxtrot",
				constant.VirtualMachine:          "bravo",
				constant.Protocol:                "tcp",
				constant.Ports:                   []any{9000},
				constant.DomainNameOverride:      "bravo.example.org",
			},
		),
		&created,
		false,
	)
	assert.Any(t, new("bravo"), created.VirtualMachine)
	assert.Any(t, new("bravo.example.org"), created.DomainNameOverride)
	var updated client.Service
	notation.MustDecode(
		c.MustCallTool(
			constant.UpdateService,
			map[string]any{
				generativeConstant.ParameterIdentifier: created.Identifier,
				constant.Ports:                         []any{9001},
				constant.DomainNameOverride:            "",
			},
		),
		&updated,
		false,
	)
	assert.Any(t, []int32{9001}, updated.Ports)
	assert.Nil(t, updated.DomainNameOverride)
}
