package whitelist

import "golang.org/x/net/publicsuffix"

func parentDomain(domain string) string {
	result, e := publicsuffix.EffectiveTLDPlusOne(domain)

	if e != nil {
		return domain
	}

	return result
}
