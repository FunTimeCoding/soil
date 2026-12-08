package service_tester

import (
	"github.com/funtimecoding/soil/pkg/assert/fixture"
	"github.com/funtimecoding/soil/pkg/backrest/response"
	"github.com/funtimecoding/soil/pkg/notation"
	systemConstant "github.com/funtimecoding/soil/pkg/system/constant"
)

func Stanzas(name string) []*response.Stanza {
	var result []*response.Stanza
	notation.MustDecode(
		fixture.Read(systemConstant.BackrestPath, name),
		&result,
		false,
	)

	return result
}
