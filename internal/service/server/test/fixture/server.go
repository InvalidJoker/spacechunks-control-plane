package fixture

import (
	"time"

	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func Server(mod ...func(s *server.Server)) server.Server {
	s := server.Server{
		ID:   "019532bb-2bd3-73ea-afc2-99f368a3eb97",
		Name: "test-server",
		Type: server.ServerTypeEphemeral,
		Ephemeral: &server.EphemeralServerSpec{
			Image: Image(),
		},
		Labels: map[string]string{"k": "v"},
		Network: &server.Network{
			Addr: "example.com",
			Port: 25565,
		},
		State:     server.ServerStateRunning,
		CreatedAt: time.Date(2025, 2, 23, 13, 12, 15, 0, time.UTC),
		UpdatedAt: time.Date(2025, 2, 28, 10, 26, 0, 0, time.UTC),
		Cluster:   Cluster(),
		ImageURL:  "example.com/my-image:latest",
	}

	for _, fn := range mod {
		fn(&s)
	}

	return s
}
