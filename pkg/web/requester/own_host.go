package requester

import "net/url"

func (r *Requester) ownHost() string {
	if r.base == nil {
		return ""
	}

	u, e := url.Parse(r.base.String())

	if e != nil {
		return ""
	}

	return u.Host
}
