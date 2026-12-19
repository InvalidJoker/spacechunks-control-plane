package postgres_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/go-cmp/cmp"
	"github.com/spacechunks/control-plane/internal/service/server/image"
	"github.com/spacechunks/control-plane/internal/service/server/test"
	"github.com/spacechunks/control-plane/internal/service/server/test/fixture"
	"github.com/stretchr/testify/require"
)

func TestCreateImage(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Image()
	)

	args := image.CreateImageDBArgs{
		ID:        expected.ID,
		Name:      expected.Name,
		Labels:    expected.Labels,
		CreatedAt: expected.CreatedAt,
		UpdatedAt: expected.UpdatedAt,
	}

	actual, err := pg.CreateImage(ctx, args)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestGetImage(t *testing.T) {
	t.Parallel()

	var (
		ctx      = context.Background()
		pg       = runDB(t)
		expected = fixture.Image()
	)

	test.InsertImages(t, expected)

	actual, err := pg.GetImage(ctx, expected.ID)
	require.NoError(t, err)

	if d := cmp.Diff(expected, actual); d != "" {
		t.Fatalf("mismatch (-want +got):\n%s", d)
	}
}

func TestUpdateImage(t *testing.T) {
	now := time.Now()
	tc := []struct {
		name     string
		args     image.UpdateImageArgs
		expected image.Image
	}{
		{
			name: "update uploaded_at",
			args: image.UpdateImageArgs{
				ID:         fixture.Image().ID,
				UploadedAt: &now,
				UpdatedAt:  now,
			},
			expected: fixture.Image(func(i *image.Image) {
				i.UploadedAt = &now
				i.UpdatedAt = now
			}),
		},
		{
			name: "update pushed_at",
			args: image.UpdateImageArgs{
				ID:        fixture.Image().ID,
				PushedAt:  &now,
				UpdatedAt: now,
			},
			expected: fixture.Image(func(i *image.Image) {
				i.PushedAt = &now
				i.UpdatedAt = now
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

			test.InsertImages(t, fixture.Image())

			actual, err := pg.UpdateImage(ctx, tt.args, nil)
			require.NoError(t, err)

			if d := cmp.Diff(tt.expected, actual); d != "" {
				t.Fatalf("mismatch (-want +got):\n%s", d)
			}
		})
	}
}
