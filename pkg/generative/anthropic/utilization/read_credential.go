package utilization

import "github.com/funtimecoding/soil/pkg/generative/anthropic/utilization/credential"

func ReadCredential(home string) *credential.Credential {
	if !Supported() {
		return nil
	}

	return ParseCredential(rawCredential(home))
}
