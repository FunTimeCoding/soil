package base

import (
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/constant"
	"github.com/luthermonson/go-proxmox"
)

func (s *Server) AddConfiguredMachine() {
	h := s.Alfa().Hypervisor
	h.AddMachine("alfa", constant.FixtureMachine, "web-server")
	h.SetMachineConfiguration(
		"alfa",
		constant.FixtureMachine,
		&proxmox.VirtualMachineConfig{
			OnBoot: true,
			Nets: map[string]string{
				constant.FixtureNetworkName: constant.FixtureNetwork,
			},
		},
	)
}
