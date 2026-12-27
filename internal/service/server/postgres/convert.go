package postgres

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/postgres/query"
	"github.com/spacechunks/control-plane/internal/service/server/server"
)

func toDomainServer(r serverRelationsRow) (server.Server, error) {
	var labels map[string]string
	if err := json.Unmarshal(r.Server.Labels, &labels); err != nil {
		return server.Server{}, fmt.Errorf("unmarshal server labels: %w", err)
	}

	ret := server.Server{
		ID:        r.Server.ID,
		Name:      r.Server.Name,
		Labels:    labels,
		State:     server.ServerState(strings.ToLower(string(r.Server.State))),
		Type:      server.ServerType(strings.ToLower(string(r.Server.Type))),
		CreatedAt: r.Server.CreatedAt.UTC(),
		UpdatedAt: r.Server.UpdatedAt.UTC(),
		Cluster: kube.Cluster{
			ID:            r.Cluster.ID,
			Name:          r.Cluster.Name,
			Slots:         r.Cluster.Slots,
			DataPlaneAddr: r.Cluster.DataPlaneAddress,
			CreatedAt:     r.Cluster.CreatedAt,
			UpdateAt:      r.Cluster.UpdatedAt,
		},
		ImageURL: r.Server.ImageUrl,
	}

	if r.Server.Address != nil {
		ret.Network = &server.Network{
			Addr: *r.Server.Address,
			Port: uint16(r.Server.Port.Int32),
		}
	}

	switch ret.Type {
	case server.ServerTypeMinigame:
		img, err := toDomainImage(*r.Image)
		if err != nil {
			return server.Server{}, fmt.Errorf("minigame img: %w", err)
		}

		ret.Minigame = &server.MinigameServerSpec{
			Image: img,
		}
	case server.ServerTypeEphemeral:
		img, err := toDomainImage(*r.Image)
		if err != nil {
			return server.Server{}, fmt.Errorf("ephemeral img: %w", err)
		}

		ret.Ephemeral = &server.EphemeralServerSpec{
			Image: img,
		}
	case server.ServerTypePersistent:
		var img *image.Image
		if r.Image != nil {
			dom, err := toDomainImage(*r.Image)
			if err != nil {
				return server.Server{}, fmt.Errorf("persistet img: %w", err)
			}
			img = &dom
		}

		ret.Persistent = &server.PersistentServerSpec{
			Image:   img,
			Volumes: nil,
		}
	default:
		return ret, fmt.Errorf("unknown server type: %s", r.Server.Type)
	}

	return ret, nil
}

func toDomainImage(img query.Image) (image.Image, error) {
	var labels map[string]string
	if err := json.Unmarshal(img.Labels, &labels); err != nil {
		return image.Image{}, fmt.Errorf("unmarshal labels: %w", err)
	}

	return image.Image{
		ID:         img.ID,
		Name:       img.Name,
		Labels:     labels,
		UploadedAt: img.UploadedAt,
		PushedAt:   img.PushedAt,
		CreatedAt:  img.CreatedAt,
		UpdatedAt:  img.UpdatedAt,
	}, nil
}
