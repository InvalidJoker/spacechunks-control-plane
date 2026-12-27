package server

import (
	"time"

	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
)

type ServerState string

const (
	ServerStatePending  ServerState = "pending"
	ServerStateCreating ServerState = "creating"
	ServerStateRunning  ServerState = "running"
	ServerStateDeleting ServerState = "deleting"
	ServerStateError    ServerState = "error"
)

func (s ServerState) String() string {
	return string(s)
}

type Minigame struct {
	ID        string
	Name      string
	Labels    map[string]string
	Image     image.Image
	Network   *Network
	State     ServerState
	Cluster   kube.Cluster
	ImageURL  string
	CreatedAt time.Time
	UpdatedAt time.Time
}

type Network struct {
	Addr string
	Port uint16
}
