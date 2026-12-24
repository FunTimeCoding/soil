package constant

const (
	CloudflareUnknownStatus           = 520
	CloudflareOriginRefusalStatus     = 521
	CloudflareConnectTimeoutStatus    = 522
	CloudflareOriginUnreachableStatus = 523
	CloudflareResponseTimeoutStatus   = 524
)

var CloudflareOriginStatuses = []int{
	CloudflareUnknownStatus,
	CloudflareOriginRefusalStatus,
	CloudflareConnectTimeoutStatus,
	CloudflareOriginUnreachableStatus,
	CloudflareResponseTimeoutStatus,
}
