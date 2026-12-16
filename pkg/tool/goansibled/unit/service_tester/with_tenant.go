package service_tester

func WithTenant(tenant string) Option {
	return func(o *Tester) {
		o.Option.Tenant = tenant
	}
}
