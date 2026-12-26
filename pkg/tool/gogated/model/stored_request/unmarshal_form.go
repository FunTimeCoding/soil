package stored_request

import "net/url"

func unmarshalForm(s string) (url.Values, error) {
	return url.ParseQuery(s)
}
