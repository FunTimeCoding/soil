package service_tester

func (o *Tester) SeedEntries() {
	o.t.Helper()
	o.seed("restart", "alice", "worker1", "nginx")
	o.seed("backup", "bob", "worker2", "postgres")
	o.seed("deploy", "alice", "worker2", "nginx")
}
