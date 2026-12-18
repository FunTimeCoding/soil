package host_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/constant"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/dependency"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/lease"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/model/workload"
	"github.com/funtimecoding/soil/pkg/tool/goatlasd/web/component"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
)

func Detail(
	name string,
	placements []*workload.Workload,
	sightings []*lease.Lease,
	dialed []*dependency.Dependency,
) gomponents.Node {
	return gomponents.Group(
		[]gomponents.Node{
			html.H1(gomponents.Text(name)),
			html.H2(gomponents.Text(constant.CarriesHeading)),
			component.WorkloadTable(placements, false, constant.NothingCarried),
			html.H2(gomponents.Text(constant.NetworkHeading)),
			component.LeaseTable(sightings, constant.NothingSeen),
			html.H2(gomponents.Text(constant.DialedHeading)),
			component.DependencyTable(dialed, false, constant.NothingDialed),
		},
	)
}
