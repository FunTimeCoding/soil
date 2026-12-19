package constant

const (
	WorkloadTable   = "workload"
	LeaseTable      = "lease"
	PowerStateTable = "power_state"

	OldWorkloadTable   = "placement"
	OldLeaseTable      = "sighting"
	OldPowerStateTable = "presence"

	OldWorkloadSequence   = "placement_identifier_seq"
	OldLeaseSequence      = "sighting_identifier_seq"
	OldPowerStateSequence = "presence_identifier_seq"
	WorkloadSequence      = "workload_identifier_seq"
	LeaseSequence         = "lease_identifier_seq"
	PowerStateSequence    = "power_state_identifier_seq"

	OldWorkloadKey   = "placement_pkey"
	OldLeaseKey      = "sighting_pkey"
	OldPowerStateKey = "presence_pkey"
	WorkloadKey      = "workload_pkey"
	LeaseKey         = "lease_pkey"
	PowerStateKey    = "power_state_pkey"

	OldWorkloadIndexName   = "placement_attribution"
	OldLeaseIndexName      = "sighting_host"
	OldPowerStateIndexName = "presence_place"
	WorkloadIndexName      = "workload_attribution"
	LeaseIndexName         = "lease_hardware_address"
	PowerStateIndexName    = "power_state_host"

	OldHostKindColumn       = "place_kind"
	OldHostIdentifierColumn = "place_identifier"
	OldHostNameColumn       = "place_name"
	OldTargetColumn         = "host"
)
