package channel_page

import "github.com/funtimecoding/soil/pkg/tool/godiscordd/service"

func New(v *service.View) *Page {
	return &Page{view: v}
}
