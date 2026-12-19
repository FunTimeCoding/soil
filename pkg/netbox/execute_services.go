package netbox

import (
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func executeServices(
	r netbox.ApiIpamServicesListRequest,
) ([]*service.Service, error) {
	rows, e := everyPage(
		func(limit int32, offset int32) ([]netbox.Service, bool, error) {
			result, _, f := r.Limit(limit).Offset(offset).Execute()

			if f != nil {
				return nil, false, refusal.Classify(f)
			}

			return result.Results, result.Next.Get() != nil, nil
		},
	)

	if e != nil {
		return nil, e
	}

	return service.NewSlice(rows), nil
}
