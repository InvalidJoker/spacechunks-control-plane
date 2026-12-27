package codec

import (
	serverv1alpha1 "github.com/spacechunks/control-plane/api/server/v1alpha1"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func MinigameServerToTransport(s server.Minigame) serverv1alpha1.MinigameServer {
	ret := serverv1alpha1.MinigameServer{
		Id:     s.ID,
		Name:   s.Name,
		Labels: new(s.Labels),
		State:  serverv1alpha1.ServerState(s.State),
	}

	if s.Network != nil {
		ret.Network = &serverv1alpha1.ServerNetwork{
			Address: s.Network.Addr,
			Port:    int(s.Network.Port),
		}
	}

	return ret
}
