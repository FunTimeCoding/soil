package netbox

import (
	"context"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set"
	"github.com/funtimecoding/soil/pkg/netbox/choice_set_record"
	"github.com/funtimecoding/soil/pkg/netbox/constant"
	"net/http"
)

func (c *Client) ChoiceSets(x context.Context) ([]*choice_set.Set, error) {
	var result choice_set_record.Page

	if e := c.rawRequest(
		x,
		http.MethodGet,
		constant.ChoiceSetListPath,
		nil,
		&result,
	); e != nil {
		return nil, e
	}

	return choice_set.NewSlice(result.Results), nil
}
