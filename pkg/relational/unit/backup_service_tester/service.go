package backup_service_tester

type Service struct {
	instances []string
	failures  map[string]error
}
