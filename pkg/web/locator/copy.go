package locator

import "maps"

import "net/url"

func (l *Locator) Copy() *Locator {
	value := url.Values{}
	maps.Copy(value, l.value)
	fragmentValue := url.Values{}
	maps.Copy(fragmentValue, l.fragmentValue)

	return &Locator{
		scheme:        l.scheme,
		user:          l.user,
		password:      l.password,
		host:          l.host,
		port:          l.port,
		basePath:      l.basePath,
		path:          l.path,
		trail:         l.trail,
		value:         value,
		fragment:      l.fragment,
		fragmentValue: fragmentValue,
	}
}
