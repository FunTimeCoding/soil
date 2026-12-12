package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/tool/gonetbox/unit/command_tester"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/client/mock_client"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/generated/client"
	"testing"
)

func TestCreateServiceFlags(t *testing.T) {
	c := mock_client.New()
	defer c.Close()
	_, _, code := command_tester.New(t).Run(
		c,
		"create-service",
		"delta",
		"--device",
		"alfa",
		"--protocol",
		"tcp",
		"--port",
		"8080",
		"--port",
		"8443",
		"--address",
		"192.0.2.7",
		"--dns-name-override",
		"delta.example.org",
	)
	assert.Integer(t, 0, code)
	assert.Count(t, 1, c.CreatedServices)
	assert.Any(
		t,
		client.CreateServiceRequest{
			Name:               "delta",
			Device:             new("alfa"),
			Protocol:           "tcp",
			Ports:              []int32{8080, 8443},
			Addresses:          &[]string{"192.0.2.7"},
			DomainNameOverride: new("delta.example.org"),
		},
		c.CreatedServices[0],
	)
}

func TestUpdateServiceSendsOnlyGivenFlagsAndClears(t *testing.T) {
	c := mock_client.New()
	defer c.Close()
	_, _, code := command_tester.New(t).Run(
		c,
		"update-service",
		"7",
		"--port",
		"9090",
		"--dns-name-override",
		"",
	)
	assert.Integer(t, 0, code)
	assert.Any(
		t,
		client.UpdateServiceRequest{
			Ports:              &[]int32{9090},
			DomainNameOverride: new(""),
		},
		c.UpdatedServices[7],
	)
}

func TestUpdateAddressDomainName(t *testing.T) {
	c := mock_client.New()
	defer c.Close()
	_, _, code := command_tester.New(t).Run(
		c,
		"update-address",
		"3",
		"--dns-name",
		"bravo.example.org",
	)
	assert.Integer(t, 0, code)
	assert.Any(
		t,
		client.UpdateAddressRequest{DomainName: new("bravo.example.org")},
		c.UpdatedAddresses[3],
	)
}

func TestCreateTextCustomFieldOnServices(t *testing.T) {
	c := mock_client.New()
	defer c.Close()
	_, _, code := command_tester.New(t).Run(
		c,
		"create-custom-field",
		"echo",
		"--kind",
		"text",
		"--object-type",
		"service",
	)
	assert.Integer(t, 0, code)
	assert.Any(
		t,
		client.CreateCustomFieldRequest{
			Name:        "echo",
			Kind:        new("text"),
			ObjectTypes: &[]string{"service"},
		},
		c.CreatedFields[0],
	)
}

func TestListServicesPassesParent(t *testing.T) {
	c := mock_client.New()
	defer c.Close()
	_, _, code := command_tester.New(t).Run(
		c,
		"list-services",
		"--virtual-machine",
		"bravo",
	)
	assert.Integer(t, 0, code)
	assert.Strings(t, []string{" bravo"}, c.ListedServices)
}
