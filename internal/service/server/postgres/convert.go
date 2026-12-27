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

func toDomainServer(r minigameServerRelationsRow) (server.Minigame, error) {
	var labels map[string]string
	if err := json.Unmarshal(r.Server.Labels, &labels); err != nil {
		return server.Minigame{}, fmt.Errorf("unmarshal server labels: %w", err)
	}

	img, err := toDomainImage(r.Image)
	if err != nil {
		return server.Minigame{}, fmt.Errorf("image: %w", err)
	}

	ret := server.Minigame{
		ID:        r.Server.ID,
		Name:      r.Server.Name,
		Labels:    labels,
		State:     server.ServerState(strings.ToLower(string(r.Server.State))),
		Image:     img,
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
