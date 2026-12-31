package service

import (
	"github.com/funtimecoding/soil/pkg/service_concern/concern"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/constant"
	"github.com/funtimecoding/soil/pkg/tool/gogitlabd/types/request_entry"
)

func requestConcerns(requests []*request_entry.Entry) []*concern.Concern {
	var result []*concern.Concern

	for _, e := range requests {
		if e.Request.Create == nil {
			continue
		}

		result = append(
			result,
			concern.New(
				constant.StaleRequest,
				e.Reference(),
				e.Request.Title,
				*e.Request.Create,
				e.Request.Link,
			),
		)
	}

	return result
}
