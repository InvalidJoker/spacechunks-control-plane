package test

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/kube"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	testdb "github.com/spacechunks/control-plane/internal/test/db"
	"github.com/stretchr/testify/require"
)

func InsertServers(t *testing.T, servers ...server.Server) {
	var (
		ctx = context.Background()
		q   = `
INSERT INTO server
    (id, type, name, state, labels,created_at, updated_at, cluster_id, image_url, image_id)
VALUES
    ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10);
`
		conn = testdb.New(t)
	)

	for _, s := range servers {
		_, err := conn.Exec(
			ctx,
			q,
			s.ID,
			strings.ToUpper(s.Type.String()),
			s.Name,
			strings.ToUpper(s.State.String()),
			s.Labels,
			s.CreatedAt,
			s.UpdatedAt,
			s.Cluster.ID,
			s.ImageURL,
			serverImageID(s),
		)
		require.NoError(t, err)

		if s.Network != nil {
			_, err := conn.Exec(
				ctx,
				"UPDATE server SET address = $1, port = $2 WHERE id = $3",
				s.Network.Addr,
				s.Network.Port,
				s.ID,
			)
			require.NoError(t, err)
		}
	}
}

func serverImageID(s server.Server) *string {
	switch s.Type {
	case server.ServerTypeEphemeral:
		return &s.Ephemeral.Image.ID
	case server.ServerTypeMinigame:
		return &s.Minigame.Image.ID
	case server.ServerTypePersistent:
		if s.Persistent.Image != nil {
			return &s.Persistent.Image.ID
		}
	}
	return nil
}

func InsertImages(t *testing.T, images ...image.Image) {
	var (
		ctx = context.Background()
		q   = `
INSERT INTO image
    (id, name, labels, uploaded_at, pushed_at, created_at, updated_at)
VALUES
    ($1, $2, $3, $4, $5, $6, $7);
`
		conn = testdb.New(t)
	)

	for _, img := range images {
		labels, err := json.Marshal(img.Labels)
		require.NoError(t, err)

		_, err = conn.Exec(
			ctx,
			q,
			img.ID,
			img.Name,
			labels,
			img.UploadedAt,
			img.PushedAt,
			img.CreatedAt,
			img.UpdatedAt,
		)
		require.NoError(t, err)
	}
}

func InsertClusters(t *testing.T, clusters ...kube.Cluster) {
	var (
		ctx = context.Background()
		q   = `
			INSERT INTO cluster (id, name, slots, data_plane_address, created_at, updated_at)
			VALUES ($1, $2, $3, $4, $5, $6)
`
		conn = testdb.New(t)
	)

	for _, c := range clusters {
		_, err := conn.Exec(ctx, q, c.ID, c.Name, c.Slots, c.DataPlaneAddr, c.CreatedAt, c.UpdateAt)
		require.NoError(t, err)
	}
}
