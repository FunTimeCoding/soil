package directory_page

import "github.com/funtimecoding/soil/pkg/tool/gobserved/types/directory"

type Page struct {
	directory    *directory.Directory
	query        string
	terms        []string
	instance     string
	instances    []string
	namedGrafana bool
}
