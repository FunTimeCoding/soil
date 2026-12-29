package result

func NewModuleCaller(
	module string,
	c *Caller,
) *ModuleCaller {
	return &ModuleCaller{Module: module, Caller: c}
}
