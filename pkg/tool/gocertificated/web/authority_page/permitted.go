package authority_page

import (
	"github.com/funtimecoding/soil/pkg/strings/join"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/convert"
	"github.com/funtimecoding/soil/pkg/tool/gocertificated/store/record"
)

func permitted(r *record.Record) string {
	c := r.Material().Certificate
	var result []string
	result = append(result, c.PermittedDNSDomains...)

	for _, a := range c.PermittedIPRanges {
		result = append(result, a.String())
	}

	for _, k := range convert.LeafKind(c.ExtKeyUsage) {
		result = append(result, string(k))
	}

	return join.CommaSpace(result)
}
