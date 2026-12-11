package directory_page

import (
	"github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"
	"strings"
)

func New(
	d *directory.Directory,
	query string,
	instance string,
	instances []string,
	namedGrafana bool,
) *Page {
	return &Page{
		directory:    d.Matching(query),
		query:        query,
		terms:        strings.Fields(query),
		instance:     instance,
		instances:    instances,
		namedGrafana: namedGrafana,
	}
}
