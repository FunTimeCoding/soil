package netbox

import (
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"github.com/funtimecoding/soil/pkg/netbox/generated/client"
	"github.com/funtimecoding/soil/pkg/netbox/refusal"
	"github.com/funtimecoding/soil/pkg/netbox/service"
)

func executeServices(
	r netbox.ApiIpamServicesListRequest,
) ([]*service.Service, error) {
	result, _, e := r.Limit(constant.PageLimit).Execute()

	if e != nil {
		return nil, refusal.Classify(e)
	}

	return service.NewSlice(result.Results), nil
}
