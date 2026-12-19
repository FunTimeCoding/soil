package utilization

import (
	"context"
	"github.com/funtimecoding/soil/pkg/generative/anthropic/utilization/credential"
)

func ReadCredential(x context.Context, home string) *credential.Credential {
	if !Supported() {
		return nil
	}

	return ParseCredential(rawCredential(x, home))
}
