package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gonetboxd/types/service_creation"

func Delta(device string) *service_creation.Creation {
	result := service_creation.New()
	result.Device = device
	result.Name = "delta"
	result.Protocol = "tcp"
	result.Ports = []int32{8080}

	return result
}
