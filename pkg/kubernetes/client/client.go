package client

import (
	"k8s.io/client-go/dynamic"
	"k8s.io/client-go/kubernetes"
	"k8s.io/client-go/rest"
	"k8s.io/metrics/pkg/client/clientset/versioned"
)

type Client struct {
	cluster       string
	configuration *rest.Config
	client        kubernetes.Interface
	metric        *versioned.Clientset
	dynamic       dynamic.Interface
	autoCleanup   bool
}
