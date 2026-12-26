package client

import (
	"github.com/funtimecoding/soil/pkg/kubernetes/constant"
	"github.com/funtimecoding/soil/pkg/kubernetes/types/custom/gateway_listener"
)

func certificateListener(
	namespace string,
	gateway string,
	o map[string]any,
) (*gateway_listener.Listener, error) {
	t, okay := o[constant.ListenerCertificateField].(map[string]any)

	if !okay {
		return nil, nil
	}

	port, _ := o[constant.ListenerPortField].(int64)
	result := gateway_listener.New(
		namespace,
		gateway,
		field(o, constant.NameField, ""),
		field(o, constant.ListenerHostField, ""),
		int(port),
	)
	references, e := objectSlice(t, constant.CertificateReferenceField)

	if e != nil {
		return nil, e
	}

	if len(references) > 0 {
		result.WithSecret(
			field(references[0], constant.NamespaceField, namespace),
			field(references[0], constant.NameField, ""),
		)
	}

	return result, nil
}
