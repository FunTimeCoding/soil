package service

import (
	"context"
	"github.com/funtimecoding/soil/pkg/proxmox/face"
	"github.com/funtimecoding/soil/pkg/tool/goproxmoxd/types/sample"
	"time"
)

func (s *Service) Refresh() []*sample.Sample {
	var result []*sample.Sample

	for _, i := range s.inventory.Instances {
		start := time.Now()
		v := sample.New(i.Name)
		v.Failure = s.attempt(
			context.Background(),
			i.Name,
			func(y context.Context, c face.ProxmoxClient) error {
				return s.sampleClient(y, c, v)
			},
		)
		v.Duration = time.Since(start)
		result = append(result, v)
	}

	s.storeFloor(buildFloor(result))

	return result
}
