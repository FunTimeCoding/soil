package backup_service_tester

func New(instances ...string) *Service {
	return &Service{instances: instances, failures: map[string]error{}}
}
