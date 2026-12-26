package unit

import (
	"github.com/funtimecoding/soil/pkg/assert"
	"github.com/funtimecoding/soil/pkg/errors/not_configured"
	"github.com/funtimecoding/soil/pkg/errors/validation"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/option"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/proxmox_instance"
	"testing"
)

func TestOptionCarriesBothFactories(t *testing.T) {
	o := option.New()
	assert.NotNil(t, o.Hypervisor)
	assert.NotNil(t, o.Shell)
}

func TestHypervisorWithoutCredentialsIsRefused(t *testing.T) {
	alfa := proxmox_instance.Instance{Name: "alfa", Host: "alfa.example"}
	_, e := option.BuildHypervisor(&alfa)
	assert.True(t, validation.Is(e))
	bravo := proxmox_instance.Instance{
		Name:   "bravo",
		Token:  "bravo",
		Secret: "secret",
	}
	_, f := option.BuildHypervisor(&bravo)
	assert.True(t, validation.Is(f))
}

func TestHypervisorWithTokenIsBuilt(t *testing.T) {
	alfa := proxmox_instance.Instance{
		Name:   "alfa",
		Host:   "alfa.example",
		Token:  "alfa",
		Secret: "secret",
	}
	c, e := option.BuildHypervisor(&alfa)
	assert.NoError(t, e)
	defer c.Close()
	assert.NotNil(t, c)
}

func TestShellWithoutCredentialsIsNotConfigured(t *testing.T) {
	alfa := proxmox_instance.Instance{Name: "alfa", Host: "alfa.example"}
	_, e := option.BuildShell(&alfa)
	assert.True(t, not_configured.Is(e))
}

func TestShellBuildsWithoutConnecting(t *testing.T) {
	alfa := proxmox_instance.Instance{
		Name:        "alfa",
		Host:        "127.0.0.1",
		SSHUser:     "alfa",
		SSHPassword: "secret",
	}
	c, e := option.BuildShell(&alfa)
	assert.NoError(t, e)
	defer c.Close()
	assert.NotNil(t, c)
}
