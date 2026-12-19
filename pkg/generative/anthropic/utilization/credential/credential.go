package credential

import "time"

type Credential struct {
	AccessToken      string
	SubscriptionType string
	RateLimitTier    string
	ExpireTime       time.Time
}
