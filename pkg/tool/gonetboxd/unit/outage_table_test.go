package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/sentry/reporter/memory"
	"github.com/funtimecoding/soil/pkg/generative/model_context_server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/server"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/unit/outage_server"
	webConstant "github.com/funtimecoding/soil/pkg/web/constant"
	"github.com/funtimecoding/soil/pkg/web/outage_tester"
	"testing"
)

func TestOperationsOnNetBoxOutage(t *testing.T) {
	spec, e := server.GetSpec()
	assert.FatalOnError(t, e)
	address := `{"address":"00:00:5e:00:53:01"}`
	outage_tester.New(t).Operations(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r)
		},
		spec,
		webConstant.OutageReaches,
		nil,
		map[string]string{"prefix": "192.0.2.0/24"},
		map[string]string{
			"SetInterfacePhysicalAddress":        address,
			"SetVirtualInterfacePhysicalAddress": address,
			"CreateCustomField":                  `{"name":"alfa","choiceSet":"bravo"}`,
			"CreateService":                      `{"name":"delta","device":"alfa","protocol":"tcp","ports":[8080]}`,
		},
	)
}

func TestToolsOnNetBoxOutage(t *testing.T) {
	outage_tester.New(t).Tools(
		func(r *memory.Memory) (*model_context_server.Server, func() error) {
			return outage_server.New(t, r)
		},
		webConstant.OutageReaches,
		nil,
		map[string]map[string]any{
			"update_journal_entry":  {"comments": "alfa"},
			"list_prefix_addresses": {"prefix": "192.0.2.0/24"},
			"set_interface_physical_address": {
				"address": "00:00:5e:00:53:01",
			},
			"set_virtual_interface_physical_address": {
				"address": "00:00:5e:00:53:01",
			},
			"create_custom_field": {"choice_set": "bravo"},
			"create_service": {
				"device":   "alfa",
				"protocol": "tcp",
				"ports":    []any{25},
			},
			"update_address": {"domain_name": "alfa.example.org"},
		},
	)
}
