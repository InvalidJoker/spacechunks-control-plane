package postgres_test

import (
	"context"
	"net/netip"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
	"github.com/jackc/pgx/v5"
	"github.com/riverqueue/river"
	"github.com/riverqueue/river/rivertype"
	"github.com/spacechunks/control-plane/internal/queue"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/server"
	"github.com/spacechunks/control-plane/internal/service/server/test"
	"github.com/spacechunks/control-plane/internal/service/server/test/fixture"
	"github.com/stretchr/testify/require"
)

func serverImage(s server.Server) *image.Image {
	switch s.Type {
	case server.ServerTypeEphemeral:
		return &s.Ephemeral.Image
	case server.ServerTypeMinigame:
		return &s.Minigame.Image
	case server.ServerTypePersistent:
		if s.Persistent.Image != nil {
			return s.Persistent.Image
		}
	}
	return nil
}

func TestCreateServer(t *testing.T) {
	tc := []struct {
		name     string
		expected server.Server
	}{
		{
			name: "ephemeral",
			expected: fixture.Server(func(s *server.Server) {
				s.Network = nil
			}),
		},
		{
			name: "minigame",
			expected: fixture.Server(func(s *server.Server) {
				s.Network = nil
				s.Type = server.ServerTypeMinigame
				s.Ephemeral = nil
				s.Minigame = &server.MinigameServerSpec{
					Image: fixture.Image(),
				}
			}),
		},
		{
			name: "persistent with image",
			expected: fixture.Server(func(s *server.Server) {
				s.Network = nil
				s.Type = server.ServerTypePersistent
				s.Ephemeral = nil
				img := fixture.Image()
				s.Persistent = &server.PersistentServerSpec{
					Image: &img,
				}
			}),
		},
		{
			name: "persistent without image",
			expected: fixture.Server(func(s *server.Server) {
				s.Network = nil
				s.Type = server.ServerTypePersistent
				s.Ephemeral = nil
				s.Persistent = &server.PersistentServerSpec{}
			}),
		},
	}

	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx    = context.Background()
				pg     = runDB(t)
				called = false
			)

			test.InsertClusters(t, fixture.Cluster())

			var imageID *string
			if img := serverImage(tt.expected); img != nil {
				test.InsertImages(t, *img)
				imageID = &img.ID
			}

			args := server.CreateServerDBArgs{
				ID:        tt.expected.ID,
				Name:      tt.expected.Name,
				Type:      tt.expected.Type,
				State:     tt.expected.State,
				Labels:    tt.expected.Labels,
				ClusterID: fixture.Cluster().ID,
				ImageID:   imageID,
				ImageURL:  tt.expected.ImageURL,
				CreatedAt: tt.expected.CreatedAt,
				UpdatedAt: tt.expected.UpdatedAt,
			}

			jobCfg := queue.JobInsertConfig{
				InsertOpts: nil,
				Args:       nil,
				Fn: func(ctx context.Context, tx pgx.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error) {
					called = true
					return nil, nil
				},
			}

			actual, err := pg.CreateServer(ctx, args, &jobCfg)
			require.NoError(t, err)

			if d := cmp.Diff(tt.expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
				t.Fatalf("mismatch (-want +got):\n%s", d)
			}

			require.True(t, called)
		})
	}
}

func TestServerByID(t *testing.T) {
	tc := []struct {
		name     string
		expected server.Server
	}{
		{
			name:     "ephemeral",
			expected: fixture.Server(),
		},
		{
			name: "minigame",
			expected: fixture.Server(func(s *server.Server) {
				s.Type = server.ServerTypeMinigame
				s.Ephemeral = nil
				s.Minigame = &server.MinigameServerSpec{
					Image: fixture.Image(),
				}
			}),
		},
		{
			name: "persistent with image",
			expected: fixture.Server(func(s *server.Server) {
				s.Type = server.ServerTypePersistent
				s.Ephemeral = nil
				img := fixture.Image()
				s.Persistent = &server.PersistentServerSpec{
					Image: &img,
				}
			}),
		},
		{
			name: "persistent without image",
			expected: fixture.Server(func(s *server.Server) {
				s.Type = server.ServerTypePersistent
				s.Ephemeral = nil
				s.Persistent = &server.PersistentServerSpec{}
			}),
		},
	}

	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var (
				ctx = context.Background()
				pg  = runDB(t)
			)

			test.InsertClusters(t, fixture.Cluster())
			if img := serverImage(tt.expected); img != nil {
				test.InsertImages(t, *img)
			}
			test.InsertServers(t, tt.expected)

			actual, err := pg.ServerByID(ctx, tt.expected.ID)
			require.NoError(t, err)

			if d := cmp.Diff(tt.expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
				t.Fatalf("mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestUpdateServer(t *testing.T) {
	now := time.Now()
	tc := []struct {
		name     string
		args     server.UpdateServerDBArgs
		expected server.Server
	}{
		{
			name: "update name",
			args: server.UpdateServerDBArgs{
				ID:        fixture.Server().ID,
				Name:      new("new-name"),
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Server) {
				s.Name = "new-name"
				s.UpdatedAt = now
			}),
		},
		{
			name: "update labels",
			args: server.UpdateServerDBArgs{
				ID:        fixture.Server().ID,
				Labels:    map[string]string{"new": "labels"},
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Server) {
				s.Labels = map[string]string{"new": "labels"}
				s.UpdatedAt = now
			}),
		},
		{
			name: "update network",
			args: server.UpdateServerDBArgs{
				ID: fixture.Server().ID,
				Network: &server.Network{
					Addr: "new",
					Port: 1337,
				},
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Server) {
				s.Network = &server.Network{
					Addr: "new",
					Port: 1337,
				}
				s.UpdatedAt = now
			}),
		},
		{
			name: "update all",
			args: server.UpdateServerDBArgs{
				ID:     fixture.Server().ID,
				Name:   new("new-name"),
				Labels: map[string]string{"2": "3"},
				Network: &server.Network{
					Addr: "new",
					Port: 1337,
				},
				State:     new(server.ServerStateDeleting),
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Server) {
				s.Name = "new-name"
				s.Labels = map[string]string{"2": "3"}
				s.Network = &server.Network{
					Addr: "new",
					Port: 1337,
				}
				s.State = server.ServerStateDeleting
				s.UpdatedAt = now
			}),
		},
		{
			name: "update state",
			args: server.UpdateServerDBArgs{
				ID:        fixture.Server().ID,
				State:     new(server.ServerStateDeleting),
				UpdatedAt: now,
			},
			expected: fixture.Server(func(s *server.Server) {
				s.State = server.ServerStateDeleting
				s.UpdatedAt = now
			}),
		},
	}
	for _, tt := range tc {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			var (
				ctx    = context.Background()
				pg     = runDB(t)
				called = false
			)

			test.InsertClusters(t, fixture.Cluster())
			test.InsertImages(t, fixture.Image())
			test.InsertServers(t, fixture.Server())

			jobCfg := queue.JobInsertConfig{
				InsertOpts: nil,
				Args:       nil,
				Fn: func(ctx context.Context, tx pgx.Tx, args river.JobArgs, opts *river.InsertOpts) (*rivertype.JobInsertResult, error) {
					called = true
					return nil, nil
				},
			}

			actual, err := pg.UpdateServer(ctx, tt.args, &jobCfg)
			require.NoError(t, err)

			require.True(t, called)

			if d := cmp.Diff(tt.expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
				t.Fatalf("mismatch (-want +got):\n%s", d)
			}
		})
	}
}

func TestDeleteServer(t *testing.T) {
	t.Parallel()
	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Server()
	)

	test.InsertClusters(t, fixture.Cluster())
	test.InsertImages(t, fixture.Image())
	test.InsertServers(t, expected)

	actual, err := pg.DeleteServer(ctx, expected.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual, cmpopts.EquateComparable(netip.Addr{})); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}

	_, err = pg.ServerByID(ctx, expected.ID)
	require.ErrorIs(t, err, server.ErrServerNotFound)
}
