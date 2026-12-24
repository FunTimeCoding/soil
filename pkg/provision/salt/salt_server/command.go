package salt_server

import (
	"encoding/json"
	"github.com/funtimecoding/soil/pkg/provision/types/salt_command_request"
	"net/http"
)

func command(r *http.Request) (*salt_command_request.Request, error) {
	result := salt_command_request.New()

	if e := json.NewDecoder(r.Body).Decode(result); e != nil {
		return nil, e
	}

	return result, nil
}
