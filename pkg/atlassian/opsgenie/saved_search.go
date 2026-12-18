package opsgenie

import (
	"context"
	"github.com/funtimecoding/soil/pkg/errors"
	"github.com/opsgenie/opsgenie-go-sdk-v2/alert"
)

func (c *Client) SavedSearch(x context.Context) *alert.SavedSearchResult {
	result, e := c.userClient.Alert.ListSavedSearches(
		x,
		&alert.ListSavedSearchRequest{},
	)
	errors.PanicOnError(e)

	return result
}
