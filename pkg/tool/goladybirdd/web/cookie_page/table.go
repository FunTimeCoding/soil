package cookie_page

import (
	"github.com/funtimecoding/soil/pkg/tool/goladybirdd/types/profile_domain"
	"github.com/funtimecoding/soil/pkg/web/component/table"
	"maragu.dev/gomponents"
	"maragu.dev/gomponents/html"
	"strconv"
)

func Table(domains []*profile_domain.Domain) gomponents.Node {
	rows := make([]gomponents.Node, 0, len(domains))

	for _, v := range domains {
		rows = append(
			rows,
			html.Tr(
				html.Td(gomponents.Text(v.Name)),
				html.Td(gomponents.Text(strconv.Itoa(v.Cookies))),
				html.Td(kept(v)),
			),
		)
	}

	return table.New("Domain", "Count", "Kept by").
		Numeric(1).
		Rows(rows).
		Empty("No cookies in the profile.").
		Node()
}
