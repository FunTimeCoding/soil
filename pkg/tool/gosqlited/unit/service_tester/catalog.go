package service_tester

import "github.com/funtimecoding/soil/pkg/tool/gosqlited/service/catalog"

func (o *Tester) Catalog() *catalog.Service {
	o.t.Helper()

	if o.catalog == nil {
		o.catalog = catalog.New(o.connections())
	}

	return o.catalog
}
