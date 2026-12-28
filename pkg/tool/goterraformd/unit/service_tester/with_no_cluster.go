package service_tester

func WithNoCluster() Option {
	return func(o *Tester) {
		o.clusterless = true
	}
}
