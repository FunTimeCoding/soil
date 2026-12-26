package option

import (
	band "github.com/funtimecoding/soil/pkg/band/face"
	"github.com/funtimecoding/soil/pkg/tool/gobandd/types/band_instance"
	"github.com/funtimecoding/soil/pkg/tool/gonetboxd/face"
	"github.com/funtimecoding/soil/pkg/web/option"
)

type Band struct {
	option.Web
	Metric    option.Web
	Inventory *band_instance.Inventory
	Engine    func(*band_instance.Instance) (band.BandClient, error)
	Netbox    func() face.Client
}
