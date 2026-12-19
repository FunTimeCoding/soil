package constant

const (
	CreateTimeColumn         = "create_time"
	UpdateTimeColumn         = "update_time"
	RequestTimeColumn        = "request_time"
	AuthenticationTimeColumn = "authentication_time"
	LastUseTimeColumn        = "last_use_time"
	ExpireTimeColumn         = "expire_time"

	OldCreateTimeColumn         = "created_at"
	OldUpdateTimeColumn         = "updated_at"
	OldRequestTimeColumn        = "requested_at"
	OldAuthenticationTimeColumn = "authenticated_at"
	OldLastUseTimeColumn        = "last_used_at"
	OldExpireTimeColumn         = "expires_at"

	UsedNonceExpireIndex        = "idx_used_nonce_expire_time"
	UsedChallengeExpireIndex    = "idx_used_challenge_expire_time"
	OldUsedNonceExpireIndex     = "idx_used_nonce_expires_at"
	OldUsedChallengeExpireIndex = "idx_used_challenge_expires_at"
)
