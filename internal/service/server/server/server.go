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

type ServerType string

const (
	ServerTypeEphemeral  = "ephemeral"
	ServerTypePersistent = "persistent"
	ServerTypeMinigame   = "minigame"
)

func (t ServerType) String() string {
	return string(t)
}

type MinigameServerSpec struct {
	Image image.Image
}

type EphemeralServerSpec struct {
	Image image.Image
}

type PersistentServerSpec struct {
	// Image is optional for servers of type persistent.
	//	- if image field is set, a root volume cannot be added and vice versa
	//	- if no image is set, a root volume must be configured
	Image   *image.Image
	Volumes []string // TODO: volume struct
}

type Server struct {
	ID         string
	Name       string
	Labels     map[string]string
	Type       ServerType
	Minigame   *MinigameServerSpec
	Ephemeral  *EphemeralServerSpec
	Persistent *PersistentServerSpec
	Network    *Network
	State      ServerState
	Cluster    kube.Cluster
	ImageURL   string
	CreatedAt  time.Time
	UpdatedAt  time.Time
}

type Network struct {
	Addr string
	Port uint16
}
