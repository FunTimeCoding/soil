package constant

const (
	InstanceKind      = "instance"
	InstanceParameter = "instance"
	InstanceFlag      = "instance"
	InstanceUsage     = "Instance name (optional when only one instance is configured)"

	ListInstances = "list_instances"
	UseInstance   = "use_instance"

	PathEnvironment = "INVENTORY_PATH"
	PathUsage       = "Inventory file path"
)

const (
	MultiInstance            = "multi_instance"
	MultiInstanceInstruction = "Multi-instance - call list_instances and use_instance before querying."
)
