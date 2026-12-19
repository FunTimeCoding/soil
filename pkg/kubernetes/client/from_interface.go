package client

import "k8s.io/client-go/kubernetes"

func FromInterface(
	k kubernetes.Interface,
	cluster string,
) *Client {
	result := Stub()
	result.client = k
	result.cluster = cluster

	return result
}
