package request_entry

import (
	"fmt"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
)

func (e *Entry) Reference() string {
	if r := e.Request.Raw.References; r != nil && r.Full != "" {
		return r.Full
	}

	return fmt.Sprintf(constant.RequestMark, e.Request.Identifier)
}
