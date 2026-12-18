package client

import "github.com/opsgenie/opsgenie-go-sdk-v2/client"

func NewServer(
	key string,
	address string,
) *Client {
	return build(key, client.ApiUrl(address))
}
