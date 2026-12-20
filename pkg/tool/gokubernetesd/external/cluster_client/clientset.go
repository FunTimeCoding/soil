package cluster_client

import "k8s.io/client-go/kubernetes"

func (c *Client) Clientset() kubernetes.Interface {
	return c.clientset
}
