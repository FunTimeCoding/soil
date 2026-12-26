package stored_request

import "net/url"

func marshalForm(form url.Values) string {
	return form.Encode()
}
