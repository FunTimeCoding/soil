package constant

import "github.com/funtimecoding/soil/pkg/lint/types/restriction"

var RestrictedLiterals = []restriction.Restriction{
	{
		Package: HTTPPackage,
		Symbol:  "Client",
		AllowedPackages: []string{
			"github.com/funtimecoding/soil/pkg/web/stall_client/pool",
			"github.com/funtimecoding/soil/pkg/generative/model_context_client",
			"github.com/funtimecoding/soil/pkg/tool/gokubernetesd/service",
		},
		Message: OwnedClientMessage,
	},
	{
		Package: HTTPPackage,
		Symbol:  "Transport",
		AllowedPackages: []string{
			"github.com/funtimecoding/soil/pkg/web/stall_client",
		},
		Message: OwnedClientMessage,
	},
	{
		Package:         ErrorResponsePackage,
		Symbol:          "Error",
		AllowedPackages: []string{ErrorResponsePackage},
		Message:         ErrorResponseMessage,
		Underlying:      true,
	},
}
