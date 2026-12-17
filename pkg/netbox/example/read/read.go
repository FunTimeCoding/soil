package read

import (
	"context"
	"github.com/funtimecoding/soil/pkg/console"
	"github.com/funtimecoding/soil/pkg/netbox"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
)

func Read(x context.Context) {
	n := netbox.NewEnvironment()
	defer n.Close()
	f := constant.Format
	readTenant(x, n, f)
	readDCIM(x, n, f)
	readIPAM(x, n, f)
	readVirtual(x, n, f)
	readUser(x, n, f)
	readExtra(x, n, f)
	readWireless(x, n, f)
	readTunnel(x, n, f)

	for _, s := range n.MustSources(x) {
		console.Format("DataSource: %s\n", s.Format(f))
	}

	for _, t := range n.MustExportTemplates(x) {
		console.Format("ExportTemplate: %s\n", t.Format(f))
	}

	for _, i := range n.MustCustomFields(x) {
		console.Format("CustomField: %s\n", i.Format(f))
	}

	for _, c := range n.MustChoiceSets(x) {
		console.Format("ChoiceSet: %s %v\n", c.Name, c.Choices)
	}

	for _, l := range n.MustCustomLinks(x) {
		console.Format("CustomLink: %s\n", l.Format(f))
	}
}
