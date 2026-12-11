package request

import (
	"github.com/funtimecoding/soil/pkg/grafana/constant"
	"strings"
)

func (d *Datasource) Variable() bool {
	return strings.HasPrefix(d.Identifier, constant.VariablePrefix) ||
		strings.HasPrefix(d.Name, constant.VariablePrefix)
}
