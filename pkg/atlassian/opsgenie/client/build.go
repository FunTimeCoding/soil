package client

import (
	"github.com/funtimecoding/soil/pkg/atlassian/constant"
	"github.com/funtimecoding/soil/pkg/web/stall_client"
	"github.com/opsgenie/opsgenie-go-sdk-v2/client"
)

func build(
	key string,
	address client.ApiUrl,
) *Client {
	p := stall_client.New().Timeout(constant.OpsgenieTimeout).Build()
	l := Configuration(key, address, p.ExchangeClient())

	return &Client{
		pool:         p,
		Account:      Account(l),
		Alert:        Alert(l),
		Contact:      Contact(l),
		Deployment:   Deployment(l),
		Escalation:   Escalation(l),
		Forward:      Forward(l),
		Heartbeat:    Heartbeat(l),
		Incident:     Incident(l),
		Integration:  Integration(l),
		Log:          Log(l),
		Maintenance:  Maintenance(l),
		Notification: Notification(l),
		Policy:       Policy(l),
		Schedule:     Schedule(l),
		Service:      Service(l),
		Team:         Team(l),
		User:         User(l),
	}
}
