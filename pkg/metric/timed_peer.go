package metric

import "github.com/funtimecoding/soil/pkg/face"

func timedPeer(w face.Worker) (face.Peer, face.PeerCalls) {
	var v any = w

	if s, okay := w.(face.PeerSource); okay {
		v = s.Peer()
	}

	p, okay := v.(face.Peer)

	if !okay {
		return nil, nil
	}

	c, okay := v.(face.PeerCalls)

	if !okay {
		return nil, nil
	}

	return p, c
}
