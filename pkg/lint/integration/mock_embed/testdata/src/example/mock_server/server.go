package mock_server

import "example/mock_client"

type Server struct {
	*mock_client.Client
}
