package client_configuration

import "k8s.io/client-go/tools/clientcmd"

func CurrentContext(path string) (string, error) {
	c, e := clientcmd.LoadFromFile(path)

	if e != nil {
		return "", e
	}

	return c.CurrentContext, nil
}
