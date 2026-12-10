package netbox

import (
	"context"
	"fmt"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set_record"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set_request"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"net/http"
)

func (c *Client) patchChoiceSet(
	x context.Context,
	v *choice_set.Set,
	choices []string,
) (*choice_set.Set, error) {
	result := choice_set_record.New()

	if e := c.rawRequest(
		x,
		http.MethodPatch,
		fmt.Sprintf("%s%d/", constant.ChoiceSetPath, v.Identifier),
		choice_set_request.New(choices),
		result,
	); e != nil {
		return nil, e
	}

	return choice_set.New(result), nil
}
